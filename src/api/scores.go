package api

import (
	"log"
	"net/http"

	"bible-quest/src/auth"
	"bible-quest/src/store"

	constellation "github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/middleware"
)

// AccountScores reports the signed-in account's points, aggregated by game
// and by difficulty. Guests have no profile and get a 401.
var AccountScores = constellation.Endpoint{
	Path:   "/api/account/scores",
	Method: constellation.GET,
	Handler: constellation.HandlerSetup{
		Api: accountScoresHandler,
	},
}

// pointsForDifficulty is the reward for solving one challenge of a game.
// Every game uses the same scale so the profile stays easy to read.
var pointsForDifficulty = map[difficulty]int{
	difficultyEasy:   10,
	difficultyMedium: 20,
	difficultyHard:   30,
}

// gameOrder and gameDisplayNames drive the profile's "by game" table.
var gameOrder = []string{
	"quiz",
	"one-word",
	"guess-the-mistake",
	"cap-or-scripture",
	"who-said",
	"crossword",
	"word-hunt",
}

var gameDisplayNames = map[string]string{
	"quiz":              "Bible Quiz",
	"one-word":          "One Word",
	"guess-the-mistake": "Guess the Mistake",
	"cap-or-scripture":  "Cap or Scripture",
	"who-said":          "Who Said This Line?",
	"crossword":         "Crossword",
	"word-hunt":         "Word Hunt",
}

// awardSolve records one solved challenge for a signed-in player. It is a
// no-op for guests and for repeat solves, and a recording failure never
// breaks the game response.
func awardSolve(r *constellation.Request, game string, level difficulty, itemID string) {
	s := store.Default()
	if s == nil {
		return
	}

	points, ok := pointsForDifficulty[level]
	if !ok {
		return
	}

	user, _, err := auth.Authenticate(asHTTPRequest(r), s)
	if err != nil || user == nil {
		// Guests can play every game; only accounts earn points.
		return
	}

	if err := s.RecordSolve(user.Username, game, itemID, level, points); err != nil {
		log.Printf("score not recorded for %s (%s/%s): %v", user.Username, game, itemID, err)
	}
}

func accountScoresHandler(r *constellation.Request, w constellation.Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	s, err := currentStore()
	if err != nil {
		sendDatabaseError(w, "Accounts are unreachable right now. Try again soon.")
		return
	}

	user, _, err := auth.Authenticate(asHTTPRequest(r), s)
	if err != nil {
		sendDatabaseError(w, "Accounts are unreachable right now. Try again soon.")
		return
	}
	if user == nil {
		w.WriteHeader(http.StatusUnauthorized)
		middleware.SendApi(w, map[string]any{
			"message": "Sign in to see your points.",
		})
		return
	}

	scores, err := s.PlayerScores(user.Username)
	if err != nil {
		sendDatabaseError(w, "Your points could not be loaded. Try again soon.")
		return
	}

	byCell := make(map[string]store.GameScore, len(scores))
	totalPoints := 0
	totalSolved := 0
	for _, score := range scores {
		byCell[score.Game+"|"+score.Difficulty] = score
		totalPoints += score.Points
		totalSolved += score.Solved
	}

	// The profile always shows every difficulty and every game, with zeros
	// where nothing has been solved yet.
	byDifficulty := make([]map[string]any, 0, len(difficulties))
	for _, level := range difficulties {
		solved, points := 0, 0
		for _, game := range gameOrder {
			if cell, ok := byCell[game+"|"+string(level)]; ok {
				solved += cell.Solved
				points += cell.Points
			}
		}
		byDifficulty = append(byDifficulty, map[string]any{
			"difficulty": string(level),
			"solved":     solved,
			"points":     points,
		})
	}

	byGame := make([]map[string]any, 0, len(gameOrder))
	for _, game := range gameOrder {
		solved, points := 0, 0
		for _, level := range difficulties {
			if cell, ok := byCell[game+"|"+string(level)]; ok {
				solved += cell.Solved
				points += cell.Points
			}
		}
		byGame = append(byGame, map[string]any{
			"game":   game,
			"name":   gameDisplayNames[game],
			"solved": solved,
			"points": points,
		})
	}

	middleware.SendApi(w, map[string]any{
		"username":      user.Username,
		"total_points":  totalPoints,
		"total_solved":  totalSolved,
		"by_difficulty": byDifficulty,
		"by_game":       byGame,
	})
}
