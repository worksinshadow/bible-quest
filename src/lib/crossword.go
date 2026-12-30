package bible_lib

// CrosswordSize is the square grid size used for each difficulty. It is the
// default when an admin adds a crossword without an explicit size; stored
// puzzles keep the size they were created with.
var CrosswordSize = map[Difficulty]int{
	Easy:   9,
	Medium: 11,
	Hard:   15,
}

// CrosswordClue links the answer in the grid to the clue shown to the player.
//
// Answers are written the way they read in the grid: uppercase letters only,
// with an underscore marking a space between words (for example "I_AM").
type CrosswordClue struct {
	Answer    string
	Clue      string
	Reference string
}

// CrosswordPuzzle describes one crossword stored in the crossword_puzzles
// and crossword_clues tables. Grid cells are either:
//
//	""  a blocked square that is never editable
//	"_" a space divider inside a multi-word answer (shown, but not typed)
//	"A" a single answer letter that the player must type
//
// Grids are square and their size is chosen by difficulty.
type CrosswordPuzzle struct {
	ID         string
	Difficulty Difficulty
	Size       int
	Title      string
	Reference  string
	Grid       [][]string
	Clues      []CrosswordClue
}
