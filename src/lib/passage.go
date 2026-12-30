// Package lib holds the shared types and settings used by the game APIs.
// The game data itself (questions, passages, puzzles, and the character
// guide) lives in the database and is loaded through src/store; the seed
// migrations in migrations/ are the reference for its shape.
package bible_lib

type Difficulty string

const (
	Easy   Difficulty = "easy"
	Medium Difficulty = "medium"
	Hard   Difficulty = "hard"
)

type PassageMistakes map[Difficulty]map[string]string

type PassageTexts map[Difficulty]string

// Versions maps each difficulty to the Bible translation its passage text
// comes from.
var Versions = map[Difficulty]string{
	Easy:   "NIV",
	Medium: "NLT",
	Hard:   "KJV",
}

// Passage is one Guess the Mistake entry: the correct text per difficulty
// plus the phrases that were changed for each difficulty. A mistake maps the
// correct phrase (the one found in the text) to the wrong phrase the player
// sees.
type Passage struct {
	ID        string
	Reference string
	Texts     PassageTexts
	Mistakes  PassageMistakes
}
