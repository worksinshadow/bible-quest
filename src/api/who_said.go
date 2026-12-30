package api

import (
	"encoding/json"
	"math/rand/v2"
	"net/http"

	constellation "github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/middleware"

	bible_lib "bible-quest/src/lib"
)

var WhoSaidRound = constellation.Endpoint{
	Path:   "/api/who-said",
	Method: constellation.GET,
	Handler: constellation.HandlerSetup{
		Api: whoSaidRoundHandler,
	},
}

var WhoSaidCheck = constellation.Endpoint{
	Path:   "/api/who-said",
	Method: constellation.POST,
	Handler: constellation.HandlerSetup{
		Api: whoSaidCheckHandler,
	},
}

type whoSaidRound struct {
	ID         string
	Difficulty difficulty
	Line       string
	Choices    []string
	Answer     int
	Reference  string
}

func (round whoSaidRound) identifier() string { return round.ID }

// whoSaidRoundsFrom converts stored questions into rounds for one difficulty.
func whoSaidRoundsFrom(questions []bible_lib.WhoSaidQuestion, level difficulty) []whoSaidRound {
	rounds := make([]whoSaidRound, 0)
	for _, q := range questions {
		if q.Difficulty != level {
			continue
		}
		rounds = append(rounds, whoSaidRound{
			ID:         q.ID,
			Difficulty: level,
			Line:       q.Line,
			Choices:    append([]string(nil), q.Choices...),
			Answer:     q.Answer,
			Reference:  q.Reference,
		})
	}
	return rounds
}

// whoSaidRounds loads the stored questions for one difficulty.
func whoSaidRounds(level difficulty) ([]whoSaidRound, error) {
	s, err := currentStore()
	if err != nil {
		return nil, err
	}

	questions, err := s.WhoSaidQuestions()
	if err != nil {
		return nil, err
	}
	return whoSaidRoundsFrom(questions, level), nil
}

// whoSaidRoundByKey finds one stored round by its "difficulty/id" key.
func whoSaidRoundByKey(key string) (whoSaidRound, bool) {
	level, id, ok := parseRoundKey(key)
	if !ok {
		return whoSaidRound{}, false
	}

	rounds, err := whoSaidRounds(level)
	if err != nil {
		return whoSaidRound{}, false
	}
	for _, round := range rounds {
		if round.ID == id {
			return round, true
		}
	}
	return whoSaidRound{}, false
}

func whoSaidRoundHandler(r *constellation.Request, w constellation.Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	level, ok := parseDifficulty(r.URL.Query().Get("difficulty"))
	if !ok {
		w.WriteHeader(http.StatusBadRequest)
		middleware.SendApi(w, map[string]any{
			"message": "Choose a difficulty before starting the game.",
		})
		return
	}

	rounds, err := whoSaidRounds(level)
	if err != nil {
		sendDatabaseError(w, "Who Said This Line? is unreachable right now. Try again soon.")
		return
	}
	if len(rounds) == 0 {
		w.WriteHeader(http.StatusNotFound)
		middleware.SendApi(w, map[string]any{
			"message": "There are no lines for that difficulty yet.",
		})
		return
	}

	round := rounds[pickRound("who-said", level, rounds)]

	choices := append([]string(nil), round.Choices...)
	rand.Shuffle(len(choices), func(i, j int) {
		choices[i], choices[j] = choices[j], choices[i]
	})

	middleware.SendApi(w, map[string]any{
		"id":         roundKey(round.Difficulty, round.ID),
		"difficulty": string(round.Difficulty),
		"line":       round.Line,
		"choices":    choices,
		"reference":  round.Reference,
		"character":  nextCharacter(round.Difficulty),
	})
}

type whoSaidPayload struct {
	ID     string `json:"id"`
	Answer string `json:"answer"`
}

func whoSaidCheckHandler(r *constellation.Request, w constellation.Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	var payload whoSaidPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		middleware.SendApi(w, map[string]any{
			"correct": false,
			"message": "That answer could not be read. Try again.",
		})
		return
	}

	round, ok := whoSaidRoundByKey(payload.ID)
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		middleware.SendApi(w, map[string]any{
			"correct": false,
			"message": "That line is no longer in the game.",
		})
		return
	}

	answer := normalizeAnswer(payload.Answer)
	if answer == "" {
		w.WriteHeader(http.StatusBadRequest)
		middleware.SendApi(w, map[string]any{
			"correct": false,
			"message": "Choose an answer before submitting.",
		})
		return
	}

	answerText := round.Choices[round.Answer]
	correct := answer == normalizeAnswer(answerText)
	if correct {
		awardSolve(r, "who-said", round.Difficulty, round.ID)
	}
	message := "Not quite. The answer is " + answerText + " — " + round.Reference + "."
	if correct {
		message = "Correct! " + answerText + " — " + round.Reference + "."
	}

	middleware.SendApi(w, map[string]any{
		"correct":    correct,
		"message":    message,
		"answerText": answerText,
		"reference":  round.Reference,
	})
}
