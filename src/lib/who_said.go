package bible_lib

// WhoSaidQuestion is one Who Said This Line? entry stored in the
// who_said_questions table. Answer is the zero-based index of the correct
// choice.
type WhoSaidQuestion struct {
	ID         string
	Difficulty Difficulty
	Line       string
	Choices    []string
	Answer     int
	Reference  string
}
