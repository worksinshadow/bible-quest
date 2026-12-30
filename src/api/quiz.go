package api

import (
	"encoding/json"
	"math/rand/v2"
	"net/http"

	bible_lib "bible-quest/src/lib"

	constellation "github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/middleware"
)

var QuizRound = constellation.Endpoint{
	Path:   "/api/quiz",
	Method: constellation.GET,
	Handler: constellation.HandlerSetup{
		Api: quizRoundHandler,
	},
}

var QuizCheck = constellation.Endpoint{
	Path:   "/api/quiz",
	Method: constellation.POST,
	Handler: constellation.HandlerSetup{
		Api: quizCheckHandler,
	},
}

type quizRound struct {
	ID         string
	Difficulty difficulty
	Prompt     string
	Choices    []string
	Answer     int
	Reference  string
}

func (round quizRound) identifier() string { return round.ID }

// quizRoundsFrom converts stored questions into rounds for one difficulty.
func quizRoundsFrom(questions []bible_lib.QuizQuestion, level difficulty) []quizRound {
	rounds := make([]quizRound, 0)
	for _, question := range questions {
		if question.Difficulty != level {
			continue
		}

		choices := append([]string(nil), question.Choices...)
		rounds = append(rounds, quizRound{
			ID:         question.ID,
			Difficulty: level,
			Prompt:     question.Prompt,
			Choices:    choices,
			Answer:     question.Answer,
			Reference:  question.Reference,
		})
	}
	return rounds
}

// quizRounds loads the stored questions for one difficulty.
func quizRounds(level difficulty) ([]quizRound, error) {
	s, err := currentStore()
	if err != nil {
		return nil, err
	}

	questions, err := s.QuizQuestions()
	if err != nil {
		return nil, err
	}
	return quizRoundsFrom(questions, level), nil
}

// quizRoundByKey finds one stored round by its "difficulty/id" key.
func quizRoundByKey(key string) (quizRound, bool) {
	level, id, ok := parseRoundKey(key)
	if !ok {
		return quizRound{}, false
	}

	rounds, err := quizRounds(level)
	if err != nil {
		return quizRound{}, false
	}
	for _, round := range rounds {
		if round.ID == id {
			return round, true
		}
	}
	return quizRound{}, false
}

func quizRoundHandler(r *constellation.Request, w constellation.Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	level, ok := parseDifficulty(r.URL.Query().Get("difficulty"))
	if !ok {
		w.WriteHeader(http.StatusBadRequest)
		middleware.SendApi(w, map[string]any{
			"message": "Choose a difficulty before starting the quiz.",
		})
		return
	}

	rounds, err := quizRounds(level)
	if err != nil {
		sendDatabaseError(w, "The quiz is unreachable right now. Try again soon.")
		return
	}
	if len(rounds) == 0 {
		w.WriteHeader(http.StatusNotFound)
		middleware.SendApi(w, map[string]any{
			"message": "There are no questions for that difficulty yet.",
		})
		return
	}

	round := rounds[pickRound("quiz", level, rounds)]

	choices := append([]string(nil), round.Choices...)
	rand.Shuffle(len(choices), func(i, j int) {
		choices[i], choices[j] = choices[j], choices[i]
	})

	middleware.SendApi(w, map[string]any{
		"id":         roundKey(round.Difficulty, round.ID),
		"difficulty": string(round.Difficulty),
		"question":   round.Prompt,
		"choices":    choices,
		"reference":  round.Reference,
		"character":  nextCharacter(round.Difficulty),
	})
}

type quizPayload struct {
	ID     string `json:"id"`
	Answer string `json:"answer"`
}

func quizCheckHandler(r *constellation.Request, w constellation.Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	var payload quizPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		middleware.SendApi(w, map[string]any{
			"correct": false,
			"message": "That answer could not be read. Try again.",
		})
		return
	}

	round, ok := quizRoundByKey(payload.ID)
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		middleware.SendApi(w, map[string]any{
			"correct": false,
			"message": "That question is no longer in the quiz.",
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
		awardSolve(r, "quiz", round.Difficulty, round.ID)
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
