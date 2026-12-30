package api

import (
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"strings"
	"unicode"

	constellation "github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/middleware"

	bible_lib "bible-quest/src/lib"
)

var GuessTheMistakePassage = constellation.Endpoint{
	Path:   "/api/guess-the-mistake",
	Method: constellation.GET,
	Handler: constellation.HandlerSetup{
		Api: guessTheMistakePassage,
	},
}

var GuessTheMistakeCheck = constellation.Endpoint{
	Path:   "/api/guess-the-mistake",
	Method: constellation.POST,
	Handler: constellation.HandlerSetup{
		Api: guessTheMistakeCheck,
	},
}

type wordFix struct {
	Given      string
	Correction string
}

type gameRound struct {
	ID         string
	Difficulty difficulty
	Reference  string
	Version    string
	Words      []string
	Answers    []int
	Fixes      []wordFix
}

func (round gameRound) identifier() string { return round.ID }

type mistakeMatch struct {
	start   int
	end     int
	correct string
	given   string
	wrong   []string
}

func tokenCore(token string) (string, string) {
	core := strings.TrimRightFunc(token, unicode.IsPunct)
	return core, token[len(core):]
}

func findMistake(correct string, tokens []string) (int, int, bool) {
	needles := strings.Fields(correct)
	if len(needles) == 0 || len(needles) > len(tokens) {
		return -1, -1, false
	}

	for start := 0; start+len(needles) <= len(tokens); start++ {
		matched := true
		for offset, needle := range needles {
			core, _ := tokenCore(tokens[start+offset])
			if !strings.EqualFold(core, needle) {
				matched = false
				break
			}
		}
		if matched {
			return start, start + len(needles) - 1, true
		}
	}

	return -1, -1, false
}

func sortMistakeMatches(matches []mistakeMatch) {
	slices.SortFunc(matches, func(a, b mistakeMatch) int {
		if a.start < b.start {
			return -1
		}
		if a.start > b.start {
			return 1
		}

		aLength := a.end - a.start
		bLength := b.end - b.start
		if aLength > bLength {
			return -1
		}
		if aLength < bLength {
			return 1
		}

		return strings.Compare(a.correct, b.correct)
	})
}

func buildRound(item bible_lib.Passage, level difficulty) gameRound {
	tokens := strings.Fields(item.Texts[level])
	round := gameRound{
		ID:         item.ID,
		Difficulty: level,
		Reference:  item.Reference,
		Version:    bible_lib.Versions[level],
		Words:      make([]string, 0, len(tokens)),
	}
	mistakes := item.Mistakes[level]
	matches := make([]mistakeMatch, 0, len(mistakes))

	for _, correct := range slices.Sorted(maps.Keys(mistakes)) {
		wrong := mistakes[correct]
		wrongTokens := strings.Fields(wrong)
		if len(wrongTokens) == 0 {
			continue
		}

		start, end, ok := findMistake(correct, tokens)
		if !ok {
			continue
		}

		matches = append(matches, mistakeMatch{
			start:   start,
			end:     end,
			correct: correct,
			given:   wrong,
			wrong:   wrongTokens,
		})
	}

	sortMistakeMatches(matches)

	for i, matchIndex := 0, 0; i < len(tokens); {
		for matchIndex < len(matches) && matches[matchIndex].start < i {
			matchIndex++
		}

		if matchIndex < len(matches) && matches[matchIndex].start == i {
			match := matches[matchIndex]
			_, suffix := tokenCore(tokens[match.end])
			replacement := append([]string(nil), match.wrong...)
			replacement[len(replacement)-1] += suffix

			for _, word := range replacement {
				round.Answers = append(round.Answers, len(round.Words))
				round.Words = append(round.Words, word)
			}
			round.Fixes = append(round.Fixes, wordFix{Given: match.given, Correction: match.correct})

			i = match.end + 1
			matchIndex++
			continue
		}

		round.Words = append(round.Words, tokens[i])
		i++
	}

	return round
}

// mistakeRoundsFrom converts stored passages into rounds for one difficulty.
func mistakeRoundsFrom(passages []bible_lib.Passage, level difficulty) []gameRound {
	rounds := make([]gameRound, 0, len(passages))
	for _, item := range passages {
		rounds = append(rounds, buildRound(item, level))
	}
	return rounds
}

// mistakeRounds loads the stored passages for one difficulty.
func mistakeRounds(level difficulty) ([]gameRound, error) {
	s, err := currentStore()
	if err != nil {
		return nil, err
	}

	passages, err := s.Passages()
	if err != nil {
		return nil, err
	}
	return mistakeRoundsFrom(passages, level), nil
}

// mistakeRoundByKey finds one stored round by its "difficulty/id" key.
func mistakeRoundByKey(key string) (gameRound, bool) {
	level, id, ok := parseRoundKey(key)
	if !ok {
		return gameRound{}, false
	}

	rounds, err := mistakeRounds(level)
	if err != nil {
		return gameRound{}, false
	}
	for _, round := range rounds {
		if round.ID == id {
			return round, true
		}
	}
	return gameRound{}, false
}

func guessTheMistakePassage(r *constellation.Request, w constellation.Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	level, ok := parseDifficulty(r.URL.Query().Get("difficulty"))
	if !ok {
		w.WriteHeader(http.StatusBadRequest)
		middleware.SendApi(w, map[string]any{
			"message": "Choose a difficulty before starting the game.",
		})
		return
	}

	rounds, err := mistakeRounds(level)
	if err != nil {
		sendDatabaseError(w, "Guess the Mistake is unreachable right now. Try again soon.")
		return
	}
	if len(rounds) == 0 {
		w.WriteHeader(http.StatusNotFound)
		middleware.SendApi(w, map[string]any{
			"message": "There are no passages for that difficulty yet.",
		})
		return
	}

	round := rounds[pickRound("guess-the-mistake", level, rounds)]

	middleware.SendApi(w, map[string]any{
		"id":         roundKey(round.Difficulty, round.ID),
		"difficulty": string(round.Difficulty),
		"reference":  round.Reference,
		"version":    round.Version,
		"words":      round.Words,
		"character":  nextCharacter(round.Difficulty),
	})
}

type guessPayload struct {
	ID    string `json:"id"`
	Words []int  `json:"words"`
	Word  *int   `json:"word"`
}

func (payload guessPayload) selectedWords() []int {
	if len(payload.Words) > 0 {
		return payload.Words
	}
	if payload.Word != nil {
		return []int{*payload.Word}
	}
	return nil
}

func describeFixes(fixes []wordFix) string {
	parts := make([]string, 0, len(fixes))
	for _, fix := range fixes {
		parts = append(parts, "“"+fix.Given+"” should be “"+fix.Correction+"”")
	}
	return strings.Join(parts, " and ")
}

func guessTheMistakeCheck(r *constellation.Request, w constellation.Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	var payload guessPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		middleware.SendApi(w, map[string]any{
			"correct": false,
			"message": "That answer could not be read. Try again.",
		})
		return
	}

	round, ok := mistakeRoundByKey(payload.ID)
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		middleware.SendApi(w, map[string]any{
			"correct": false,
			"message": "That passage is no longer in the quest.",
		})
		return
	}

	selected := make(map[int]bool)
	for _, index := range payload.selectedWords() {
		if index < 0 || index >= len(round.Words) {
			w.WriteHeader(http.StatusBadRequest)
			middleware.SendApi(w, map[string]any{
				"correct": false,
				"message": "One of those words is not in the passage.",
			})
			return
		}
		selected[index] = true
	}

	correct := false
	message := ""
	description := describeFixes(round.Fixes)

	if len(round.Answers) == 0 {
		correct = len(selected) == 0
		if correct {
			message = "Correct — this passage has no mistake."
		} else {
			message = "This passage was already right. There was no word to swap."
		}
	} else {
		correct = true
		for _, answer := range round.Answers {
			if !selected[answer] {
				correct = false
				break
			}
		}

		if correct {
			if len(round.Answers) > 1 {
				message = "All mistakes found! " + description + "."
			} else {
				message = "Spot on! " + description + "."
			}
		} else if len(selected) == 0 {
			message = "There is a mistake here: " + description + "."
		} else {
			message = "Not quite. " + description + "."
		}
	}

	if correct {
		awardSolve(r, "guess-the-mistake", round.Difficulty, round.ID)
	}

	indices := append([]int(nil), round.Answers...)
	if indices == nil {
		indices = []int{}
	}

	fixes := make([]map[string]string, 0, len(round.Fixes))
	for _, fix := range round.Fixes {
		fixes = append(fixes, map[string]string{"given": fix.Given, "correction": fix.Correction})
	}

	firstIndex := -1
	if len(indices) > 0 {
		firstIndex = indices[0]
	}

	middleware.SendApi(w, map[string]any{
		"correct":        correct,
		"message":        message,
		"mistakeIndex":   firstIndex,
		"mistakeIndices": indices,
		"fixes":          fixes,
		"hasMistake":     len(indices) > 0,
	})
}
