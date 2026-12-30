package bible_lib

// WordHuntSize is the square grid size used for each difficulty. It is the
// default when an admin adds a word hunt without an explicit size; stored
// puzzles keep the size they were created with.
var WordHuntSize = map[Difficulty]int{
	Easy:   8,
	Medium: 10,
	Hard:   12,
}

// WordHuntWord links a hidden answer in the grid to the clue shown to the
// player.
//
// Answers use uppercase letters only. Spaces are written as underscores in the
// data (for example "BURNING_BUSH") but are matched as letters in the grid.
type WordHuntWord struct {
	Answer    string
	Clue      string
	Reference string
}

// WordHuntPuzzle describes one word-search round stored in the
// word_hunt_puzzles and word_hunt_words tables. Grid cells are single
// uppercase letters, or a space for a cell that does not belong to an answer.
// Blank cells are filled with random letters when the puzzle is built. Answers
// run across, down, or diagonally, and may appear forward or backward.
type WordHuntPuzzle struct {
	ID         string
	Difficulty Difficulty
	Size       int
	Title      string
	Grid       [][]string
	Words      []WordHuntWord
}
