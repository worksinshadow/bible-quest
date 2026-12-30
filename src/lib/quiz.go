package bible_lib

// QuizQuestion is one Bible Quiz entry stored in the quiz_questions table.
// Answer is the zero-based index of the correct choice.
type QuizQuestion struct {
	ID         string
	Difficulty Difficulty
	Prompt     string
	Choices    []string
	Answer     int
	Reference  string
}
