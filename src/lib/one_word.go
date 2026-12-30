package bible_lib

const (
	OneWordCharacter = "character"
	OneWordBook      = "book"
)

// OneWordClue is one One Word entry stored in the one_word_clues table.
type OneWordClue struct {
	ID         string
	Difficulty Difficulty
	Word       string
	Kind       string
	Answer     string
	Aliases    []string
	Reference  string
}
