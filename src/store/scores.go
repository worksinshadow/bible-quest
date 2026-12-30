package store

import (
	bible_lib "bible-quest/src/lib"
)

// GameScore is one game/difficulty cell of a player's score summary.
type GameScore struct {
	Game       string
	Difficulty string
	Solved     int
	Points     int
}

// RecordSolve stores the first correct solve of one challenge for an account.
// Solving the same game item again is ignored, so points can never be farmed
// by repeating a round.
func (s *Store) RecordSolve(username, game, itemID string, level bible_lib.Difficulty, points int) error {
	_, err := s.exec(`
		INSERT INTO solves (username, game, item_id, difficulty, points)
		SELECT ?, ?, ?, ?, ?
		WHERE NOT EXISTS (
			SELECT 1 FROM solves WHERE username = ? AND game = ? AND item_id = ?
		)
	`, username, game, itemID, string(level), points, username, game, itemID)
	return err
}

// PlayerScores aggregates an account's solves by game and difficulty.
func (s *Store) PlayerScores(username string) ([]GameScore, error) {
	rows, err := s.query(`
		SELECT game, difficulty, COUNT(*) AS solved, COALESCE(SUM(points), 0) AS points
		FROM solves
		WHERE username = ?
		GROUP BY game, difficulty
		ORDER BY game, difficulty
	`, username)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	scores := make([]GameScore, 0)
	for rows.Next() {
		var score GameScore
		var solved, points int64
		if err := rows.Scan(&score.Game, &score.Difficulty, &solved, &points); err != nil {
			return nil, err
		}
		score.Solved = int(solved)
		score.Points = int(points)
		scores = append(scores, score)
	}
	return scores, rows.Err()
}
