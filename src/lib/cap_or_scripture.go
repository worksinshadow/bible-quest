package bible_lib

// CapOrScriptureItem is one Cap or Scripture round stored in the
// cap_or_scripture_items table. Scripture marks a real Bible passage; a cap
// carries an explanation instead of a reference.
type CapOrScriptureItem struct {
	ID          string
	Difficulty  Difficulty
	Reference   string
	Text        string
	Scripture   bool
	Choices     []string
	Explanation string
}
