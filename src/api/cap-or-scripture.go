package api

import (
	"encoding/json"
	"math/rand/v2"
	"net/http"

	"github.com/RyannKim327/constellation/middleware"

	constellation "github.com/RyannKim327/constellation"

	bible_lib "bible-quest/src/lib"
)

const capAnswer = "Non-scripture"

var CapOrScriptureRound = constellation.Endpoint{
	Path:   "/api/cap-or-scripture",
	Method: constellation.GET,
	Handler: constellation.HandlerSetup{
		Api: capOrScriptureRoundHandler,
	},
}

var CapOrScriptureCheck = constellation.Endpoint{
	Path:   "/api/cap-or-scripture",
	Method: constellation.POST,
	Handler: constellation.HandlerSetup{
		Api: capOrScriptureCheckHandler,
	},
}

type capOrScriptureRound struct {
	ID          string
	Difficulty  difficulty
	Text        string
	Choices     []string
	Answer      string
	Reference   string
	Scripture   bool
	Explanation string
}

func (round capOrScriptureRound) identifier() string { return round.ID }

// capOrScriptureRoundsFrom converts stored items into rounds for one difficulty.
func capOrScriptureRoundsFrom(items []bible_lib.CapOrScriptureItem, level difficulty) []capOrScriptureRound {
	rounds := make([]capOrScriptureRound, 0)
	for _, item := range items {
		if item.Difficulty != level {
			continue
		}

		answer := capAnswer
		reference := ""
		if item.Scripture {
			answer = item.Reference
			reference = item.Reference
		}

		rounds = append(rounds, capOrScriptureRound{
			ID:          item.ID,
			Difficulty:  level,
			Text:        item.Text,
			Choices:     append([]string(nil), item.Choices...),
			Answer:      answer,
			Reference:   reference,
			Scripture:   item.Scripture,
			Explanation: item.Explanation,
		})
	}
	return rounds
}

// capOrScriptureRounds loads the stored items for one difficulty.
func capOrScriptureRounds(level difficulty) ([]capOrScriptureRound, error) {
	s, err := currentStore()
	if err != nil {
		return nil, err
	}

	items, err := s.CapOrScriptureItems()
	if err != nil {
		return nil, err
	}
	return capOrScriptureRoundsFrom(items, level), nil
}

// capOrScriptureRoundByKey finds one stored round by its "difficulty/id" key.
func capOrScriptureRoundByKey(key string) (capOrScriptureRound, bool) {
	level, id, ok := parseRoundKey(key)
	if !ok {
		return capOrScriptureRound{}, false
	}

	rounds, err := capOrScriptureRounds(level)
	if err != nil {
		return capOrScriptureRound{}, false
	}
	for _, round := range rounds {
		if round.ID == id {
			return round, true
		}
	}
	return capOrScriptureRound{}, false
}

func capOrScriptureRoundHandler(r *constellation.Request, w constellation.Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	level, ok := parseDifficulty(r.URL.Query().Get("difficulty"))
	if !ok {
		w.WriteHeader(http.StatusBadRequest)
		middleware.SendApi(w, map[string]any{
			"message": "Choose a difficulty before starting the game.",
		})
		return
	}

	rounds, err := capOrScriptureRounds(level)
	if err != nil {
		sendDatabaseError(w, "Cap or Scripture is unreachable right now. Try again soon.")
		return
	}
	if len(rounds) == 0 {
		w.WriteHeader(http.StatusNotFound)
		middleware.SendApi(w, map[string]any{
			"message": "There are no passages for that difficulty yet.",
		})
		return
	}

	round := rounds[pickRound("cap-or-scripture", level, rounds)]

	choices := append([]string(nil), round.Choices...)
	rand.Shuffle(len(choices), func(i, j int) {
		choices[i], choices[j] = choices[j], choices[i]
	})

	middleware.SendApi(w, map[string]any{
		"id":         roundKey(round.Difficulty, round.ID),
		"difficulty": string(round.Difficulty),
		"text":       round.Text,
		"choices":    choices,
		"character":  nextCharacter(round.Difficulty),
	})
}

type capOrScripturePayload struct {
	ID     string `json:"id"`
	Answer string `json:"answer"`
}

func isCapAnswer(value string) bool {
	switch normalizeAnswer(value) {
	case "cap", "non scripture", capAnswer:
		return true
	default:
		return false
	}
}

func capOrScriptureCheckHandler(r *constellation.Request, w constellation.Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	var payload capOrScripturePayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		middleware.SendApi(w, map[string]any{
			"correct": false,
			"message": "That answer could not be read. Try again.",
		})
		return
	}

	round, ok := capOrScriptureRoundByKey(payload.ID)
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		middleware.SendApi(w, map[string]any{
			"correct": false,
			"message": "That passage is no longer in the game.",
		})
		return
	}

	guess := normalizeAnswer(payload.Answer)
	if guess == "" {
		w.WriteHeader(http.StatusBadRequest)
		middleware.SendApi(w, map[string]any{
			"correct": false,
			"message": "Choose a passage or Non-scripture before submitting.",
		})
		return
	}

	correct := guess == normalizeAnswer(round.Answer)
	if !correct && !round.Scripture && isCapAnswer(guess) {
		correct = true
	}
	if correct {
		awardSolve(r, "cap-or-scripture", round.Difficulty, round.ID)
	}

	kind := "cap"
	reference := ""
	answerText := round.Answer
	message := "Not quite. That passage is a cap — it is not found in the Bible."
	if round.Scripture {
		kind = "scripture"
		reference = round.Reference
		message = "Not quite. That passage is " + round.Reference + "."
	}
	if correct && round.Scripture {
		message = "Correct! That passage is " + round.Reference + "."
	}
	if correct && !round.Scripture {
		message = "Correct! That passage is a cap — it is not found in the Bible."
	}

	result := map[string]any{
		"correct":    correct,
		"message":    message,
		"answerText": answerText,
		"kind":       kind,
		"reference":  reference,
	}
	if !round.Scripture && round.Explanation != "" {
		result["explanation"] = round.Explanation
	}
	middleware.SendApi(w, result)
}
