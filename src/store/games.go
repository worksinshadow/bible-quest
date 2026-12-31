package store

import (
	"database/sql"
	"encoding/json"
	"fmt"

	bible_lib "bible-quest/src/lib"
)

// The loaders below return the same struct types the game APIs used when the
// data lived in src/lib, so the round builders did not have to change shape.
// List-valued columns (choices, aliases, grids) are stored as JSON text.

func jsonText(value any) (string, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (s *Store) Characters() ([]bible_lib.BibleCharacter, error) {
	rows, err := s.query("SELECT key, name, role, verse FROM characters ORDER BY position, key")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	characters := make([]bible_lib.BibleCharacter, 0)
	for rows.Next() {
		var character bible_lib.BibleCharacter
		if err := rows.Scan(&character.Key, &character.Name, &character.Role, &character.Verse); err != nil {
			return nil, err
		}
		characters = append(characters, character)
	}
	return characters, rows.Err()
}

func (s *Store) CharacterPool(level bible_lib.Difficulty) ([]bible_lib.BibleCharacter, error) {
	rows, err := s.query(`
		SELECT characters.key, characters.name, characters.role, characters.verse
		FROM character_pools
		JOIN characters ON characters.key = character_pools.character_key
		WHERE character_pools.difficulty = ?
		ORDER BY character_pools.position
	`, string(level))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	characters := make([]bible_lib.BibleCharacter, 0)
	for rows.Next() {
		var character bible_lib.BibleCharacter
		if err := rows.Scan(&character.Key, &character.Name, &character.Role, &character.Verse); err != nil {
			return nil, err
		}
		characters = append(characters, character)
	}
	return characters, rows.Err()
}

func (s *Store) Passages() ([]bible_lib.Passage, error) {
	passages, err := s.passageRows()
	if err != nil {
		return nil, err
	}
	if err := s.fillPassageTexts(passages); err != nil {
		return nil, err
	}
	if err := s.fillPassageMistakes(passages); err != nil {
		return nil, err
	}
	return passages, nil
}

func (s *Store) passageRows() ([]bible_lib.Passage, error) {
	rows, err := s.query("SELECT id, reference FROM passages ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	passages := make([]bible_lib.Passage, 0)
	for rows.Next() {
		var passage bible_lib.Passage
		if err := rows.Scan(&passage.ID, &passage.Reference); err != nil {
			return nil, err
		}
		passage.Texts = bible_lib.PassageTexts{}
		passage.Mistakes = bible_lib.PassageMistakes{}
		passages = append(passages, passage)
	}
	return passages, rows.Err()
}

func (s *Store) fillPassageTexts(passages []bible_lib.Passage) error {
	rows, err := s.query("SELECT passage_id, difficulty, text FROM passage_texts ORDER BY passage_id, difficulty")
	if err != nil {
		return err
	}
	defer rows.Close()

	byID := passagesByID(passages)
	for rows.Next() {
		var passageID, level, text string
		if err := rows.Scan(&passageID, &level, &text); err != nil {
			return err
		}
		if passage, ok := byID[passageID]; ok {
			passage.Texts[bible_lib.Difficulty(level)] = text
		}
	}
	return rows.Err()
}

func (s *Store) fillPassageMistakes(passages []bible_lib.Passage) error {
	// The map key is the correct phrase (found in the passage text) and the
	// value is the wrong phrase the player sees.
	rows, err := s.query("SELECT passage_id, difficulty, correct_phrase, wrong_phrase FROM passage_mistakes ORDER BY passage_id, difficulty, correct_phrase")
	if err != nil {
		return err
	}
	defer rows.Close()

	byID := passagesByID(passages)
	for rows.Next() {
		var passageID, level, correct, wrong string
		if err := rows.Scan(&passageID, &level, &correct, &wrong); err != nil {
			return err
		}
		passage, ok := byID[passageID]
		if !ok {
			continue
		}
		if passage.Mistakes[bible_lib.Difficulty(level)] == nil {
			passage.Mistakes[bible_lib.Difficulty(level)] = make(map[string]string)
		}
		passage.Mistakes[bible_lib.Difficulty(level)][correct] = wrong
	}
	return rows.Err()
}

func passagesByID(passages []bible_lib.Passage) map[string]*bible_lib.Passage {
	byID := make(map[string]*bible_lib.Passage, len(passages))
	for i := range passages {
		byID[passages[i].ID] = &passages[i]
	}
	return byID
}

func (s *Store) QuizQuestions() ([]bible_lib.QuizQuestion, error) {
	rows, err := s.query("SELECT id, difficulty, prompt, choices, answer, reference FROM quiz_questions ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	questions := make([]bible_lib.QuizQuestion, 0)
	for rows.Next() {
		var (
			question    bible_lib.QuizQuestion
			choicesText string
			level       string
		)
		if err := rows.Scan(&question.ID, &level, &question.Prompt, &choicesText, &question.Answer, &question.Reference); err != nil {
			return nil, err
		}
		question.Difficulty = bible_lib.Difficulty(level)
		if err := json.Unmarshal([]byte(choicesText), &question.Choices); err != nil {
			return nil, fmt.Errorf("quiz question %s: %w", question.ID, err)
		}
		questions = append(questions, question)
	}
	return questions, rows.Err()
}

func (s *Store) OneWordClues() ([]bible_lib.OneWordClue, error) {
	rows, err := s.query("SELECT id, difficulty, word, kind, answer, aliases, reference FROM one_word_clues ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	clues := make([]bible_lib.OneWordClue, 0)
	for rows.Next() {
		var (
			clue        bible_lib.OneWordClue
			level       string
			aliasesText string
		)
		if err := rows.Scan(&clue.ID, &level, &clue.Word, &clue.Kind, &clue.Answer, &aliasesText, &clue.Reference); err != nil {
			return nil, err
		}
		clue.Difficulty = bible_lib.Difficulty(level)
		if err := json.Unmarshal([]byte(aliasesText), &clue.Aliases); err != nil {
			return nil, fmt.Errorf("one word clue %s: %w", clue.ID, err)
		}
		clues = append(clues, clue)
	}
	return clues, rows.Err()
}

func (s *Store) CapOrScriptureItems() ([]bible_lib.CapOrScriptureItem, error) {
	rows, err := s.query("SELECT id, difficulty, reference, text, scripture, choices, explanation FROM cap_or_scripture_items ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]bible_lib.CapOrScriptureItem, 0)
	for rows.Next() {
		var (
			item        bible_lib.CapOrScriptureItem
			level       string
			scripture   int
			choicesText string
		)
		if err := rows.Scan(&item.ID, &level, &item.Reference, &item.Text, &scripture, &choicesText, &item.Explanation); err != nil {
			return nil, err
		}
		item.Difficulty = bible_lib.Difficulty(level)
		item.Scripture = scripture != 0
		if err := json.Unmarshal([]byte(choicesText), &item.Choices); err != nil {
			return nil, fmt.Errorf("cap or scripture item %s: %w", item.ID, err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) WhoSaidQuestions() ([]bible_lib.WhoSaidQuestion, error) {
	rows, err := s.query("SELECT id, difficulty, line, choices, answer, reference FROM who_said_questions ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	questions := make([]bible_lib.WhoSaidQuestion, 0)
	for rows.Next() {
		var (
			question    bible_lib.WhoSaidQuestion
			level       string
			choicesText string
		)
		if err := rows.Scan(&question.ID, &level, &question.Line, &choicesText, &question.Answer, &question.Reference); err != nil {
			return nil, err
		}
		question.Difficulty = bible_lib.Difficulty(level)
		if err := json.Unmarshal([]byte(choicesText), &question.Choices); err != nil {
			return nil, fmt.Errorf("who said question %s: %w", question.ID, err)
		}
		questions = append(questions, question)
	}
	return questions, rows.Err()
}

func (s *Store) CrosswordPuzzles() ([]bible_lib.CrosswordPuzzle, error) {
	rows, err := s.query("SELECT id, difficulty, size, title, reference, grid FROM crossword_puzzles ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	puzzles := make([]bible_lib.CrosswordPuzzle, 0)
	for rows.Next() {
		var (
			puzzle   bible_lib.CrosswordPuzzle
			level    string
			gridText string
		)
		if err := rows.Scan(&puzzle.ID, &level, &puzzle.Size, &puzzle.Title, &puzzle.Reference, &gridText); err != nil {
			return nil, err
		}
		puzzle.Difficulty = bible_lib.Difficulty(level)
		if err := json.Unmarshal([]byte(gridText), &puzzle.Grid); err != nil {
			return nil, fmt.Errorf("crossword %s: %w", puzzle.ID, err)
		}
		puzzles = append(puzzles, puzzle)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := s.fillCrosswordClues(puzzles); err != nil {
		return nil, err
	}
	return puzzles, nil
}

func (s *Store) fillCrosswordClues(puzzles []bible_lib.CrosswordPuzzle) error {
	rows, err := s.query("SELECT puzzle_id, answer, clue, reference FROM crossword_clues ORDER BY puzzle_id, answer")
	if err != nil {
		return err
	}
	defer rows.Close()

	byID := crosswordPuzzlesByID(puzzles)
	for rows.Next() {
		var puzzleID, answer, clue, reference string
		if err := rows.Scan(&puzzleID, &answer, &clue, &reference); err != nil {
			return err
		}
		puzzle, ok := byID[puzzleID]
		if !ok {
			continue
		}
		puzzle.Clues = append(puzzle.Clues, bible_lib.CrosswordClue{Answer: answer, Clue: clue, Reference: reference})
	}
	return rows.Err()
}

func crosswordPuzzlesByID(puzzles []bible_lib.CrosswordPuzzle) map[string]*bible_lib.CrosswordPuzzle {
	byID := make(map[string]*bible_lib.CrosswordPuzzle, len(puzzles))
	for i := range puzzles {
		byID[puzzles[i].ID] = &puzzles[i]
	}
	return byID
}

func (s *Store) WordHuntPuzzles() ([]bible_lib.WordHuntPuzzle, error) {
	rows, err := s.query("SELECT id, difficulty, size, title, grid FROM word_hunt_puzzles ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	puzzles := make([]bible_lib.WordHuntPuzzle, 0)
	for rows.Next() {
		var (
			puzzle   bible_lib.WordHuntPuzzle
			level    string
			gridText string
		)
		if err := rows.Scan(&puzzle.ID, &level, &puzzle.Size, &puzzle.Title, &gridText); err != nil {
			return nil, err
		}
		puzzle.Difficulty = bible_lib.Difficulty(level)
		if err := json.Unmarshal([]byte(gridText), &puzzle.Grid); err != nil {
			return nil, fmt.Errorf("word hunt %s: %w", puzzle.ID, err)
		}
		puzzles = append(puzzles, puzzle)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := s.fillWordHuntWords(puzzles); err != nil {
		return nil, err
	}
	return puzzles, nil
}

func (s *Store) fillWordHuntWords(puzzles []bible_lib.WordHuntPuzzle) error {
	rows, err := s.query("SELECT puzzle_id, answer, clue, reference FROM word_hunt_words ORDER BY puzzle_id, answer")
	if err != nil {
		return err
	}
	defer rows.Close()

	byID := make(map[string]*bible_lib.WordHuntPuzzle, len(puzzles))
	for i := range puzzles {
		byID[puzzles[i].ID] = &puzzles[i]
	}
	for rows.Next() {
		var puzzleID, answer, clue, reference string
		if err := rows.Scan(&puzzleID, &answer, &clue, &reference); err != nil {
			return err
		}
		puzzle, ok := byID[puzzleID]
		if !ok {
			continue
		}
		puzzle.Words = append(puzzle.Words, bible_lib.WordHuntWord{Answer: answer, Clue: clue, Reference: reference})
	}
	return rows.Err()
}

// The Add methods below back the admin game-data endpoints. Each one inserts
// only when the id is not taken yet and reports whether a row was written.

func rowWritten(result sql.Result) (bool, error) {
	rows, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return rows == 1, nil
}

func (s *Store) AddQuizQuestion(question bible_lib.QuizQuestion) (bool, error) {
	choices, err := jsonText(question.Choices)
	if err != nil {
		return false, err
	}
	result, err := s.exec(`
		INSERT INTO quiz_questions (id, difficulty, prompt, choices, answer, reference)
		SELECT ?, ?, ?, ?, ?, ?
		WHERE NOT EXISTS (SELECT 1 FROM quiz_questions WHERE id = ?)
	`, question.ID, string(question.Difficulty), question.Prompt, choices, question.Answer, question.Reference, question.ID)
	if err != nil {
		return false, err
	}
	return rowWritten(result)
}

func (s *Store) AddOneWordClue(clue bible_lib.OneWordClue) (bool, error) {
	aliases, err := jsonText(orEmptySlice(clue.Aliases))
	if err != nil {
		return false, err
	}
	result, err := s.exec(`
		INSERT INTO one_word_clues (id, difficulty, word, kind, answer, aliases, reference)
		SELECT ?, ?, ?, ?, ?, ?, ?
		WHERE NOT EXISTS (SELECT 1 FROM one_word_clues WHERE id = ?)
	`, clue.ID, string(clue.Difficulty), clue.Word, clue.Kind, clue.Answer, aliases, clue.Reference, clue.ID)
	if err != nil {
		return false, err
	}
	return rowWritten(result)
}

func orEmptySlice(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

func (s *Store) AddPassage(passage bible_lib.Passage) (bool, error) {
	tx, err := s.conn.DB.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	existing := tx.QueryRow(s.rebind("SELECT 1 FROM passages WHERE id = ?"), passage.ID)
	var found int
	if err := existing.Scan(&found); err == nil {
		return false, nil
	} else if err != sql.ErrNoRows {
		return false, err
	}

	if _, err := tx.Exec(s.rebind("INSERT INTO passages (id, reference) VALUES (?, ?)"),
		passage.ID, passage.Reference); err != nil {
		return false, err
	}

	for _, level := range []bible_lib.Difficulty{bible_lib.Easy, bible_lib.Medium, bible_lib.Hard} {
		text, ok := passage.Texts[level]
		if !ok {
			continue
		}
		if _, err := tx.Exec(s.rebind(`
			INSERT INTO passage_texts (passage_id, difficulty, text) VALUES (?, ?, ?)
		`), passage.ID, string(level), text); err != nil {
			return false, err
		}
	}

	for _, level := range []bible_lib.Difficulty{bible_lib.Easy, bible_lib.Medium, bible_lib.Hard} {
		mistakes := passage.Mistakes[level]
		for correct, wrong := range mistakes {
			if _, err := tx.Exec(s.rebind(`
				INSERT INTO passage_mistakes (passage_id, difficulty, correct_phrase, wrong_phrase) VALUES (?, ?, ?, ?)
			`), passage.ID, string(level), correct, wrong); err != nil {
				return false, err
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

func (s *Store) AddCapOrScriptureItem(item bible_lib.CapOrScriptureItem) (bool, error) {
	choices, err := jsonText(item.Choices)
	if err != nil {
		return false, err
	}
	scripture := 0
	if item.Scripture {
		scripture = 1
	}
	result, err := s.exec(`
		INSERT INTO cap_or_scripture_items (id, difficulty, reference, text, scripture, choices, explanation)
		SELECT ?, ?, ?, ?, ?, ?, ?
		WHERE NOT EXISTS (SELECT 1 FROM cap_or_scripture_items WHERE id = ?)
	`, item.ID, string(item.Difficulty), item.Reference, item.Text, scripture, choices, item.Explanation, item.ID)
	if err != nil {
		return false, err
	}
	return rowWritten(result)
}

func (s *Store) AddWhoSaidQuestion(question bible_lib.WhoSaidQuestion) (bool, error) {
	choices, err := jsonText(question.Choices)
	if err != nil {
		return false, err
	}
	result, err := s.exec(`
		INSERT INTO who_said_questions (id, difficulty, line, choices, answer, reference)
		SELECT ?, ?, ?, ?, ?, ?
		WHERE NOT EXISTS (SELECT 1 FROM who_said_questions WHERE id = ?)
	`, question.ID, string(question.Difficulty), question.Line, choices, question.Answer, question.Reference, question.ID)
	if err != nil {
		return false, err
	}
	return rowWritten(result)
}

func (s *Store) AddCrosswordPuzzle(puzzle bible_lib.CrosswordPuzzle) (bool, error) {
	grid, err := jsonText(puzzle.Grid)
	if err != nil {
		return false, err
	}

	tx, err := s.conn.DB.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	result, err := tx.Exec(s.rebind(`
		INSERT INTO crossword_puzzles (id, difficulty, size, title, reference, grid)
		SELECT ?, ?, ?, ?, ?, ?
		WHERE NOT EXISTS (SELECT 1 FROM crossword_puzzles WHERE id = ?)
	`), puzzle.ID, string(puzzle.Difficulty), puzzle.Size, puzzle.Title, puzzle.Reference, grid, puzzle.ID)
	if err != nil {
		return false, err
	}
	written, err := rowWritten(result)
	if err != nil {
		return false, err
	}
	if !written {
		return false, nil
	}

	for _, clue := range puzzle.Clues {
		if _, err := tx.Exec(s.rebind(`
			INSERT INTO crossword_clues (puzzle_id, answer, clue, reference) VALUES (?, ?, ?, ?)
		`), puzzle.ID, clue.Answer, clue.Clue, clue.Reference); err != nil {
			return false, err
		}
	}

	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

func (s *Store) AddWordHuntPuzzle(puzzle bible_lib.WordHuntPuzzle) (bool, error) {
	grid, err := jsonText(puzzle.Grid)
	if err != nil {
		return false, err
	}

	tx, err := s.conn.DB.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	result, err := tx.Exec(s.rebind(`
		INSERT INTO word_hunt_puzzles (id, difficulty, size, title, grid)
		SELECT ?, ?, ?, ?, ?
		WHERE NOT EXISTS (SELECT 1 FROM word_hunt_puzzles WHERE id = ?)
	`), puzzle.ID, string(puzzle.Difficulty), puzzle.Size, puzzle.Title, grid, puzzle.ID)
	if err != nil {
		return false, err
	}
	written, err := rowWritten(result)
	if err != nil {
		return false, err
	}
	if !written {
		return false, nil
	}

	for _, word := range puzzle.Words {
		if _, err := tx.Exec(s.rebind(`
			INSERT INTO word_hunt_words (puzzle_id, answer, clue, reference) VALUES (?, ?, ?, ?)
		`), puzzle.ID, word.Answer, word.Clue, word.Reference); err != nil {
			return false, err
		}
	}

	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

// The Update methods below back the admin edit forms. Each one replaces the
// stored row (and its child rows, when a puzzle has clues or words) and
// reports whether an entry with that id existed.

func (s *Store) UpdateQuizQuestion(question bible_lib.QuizQuestion) (bool, error) {
	choices, err := jsonText(question.Choices)
	if err != nil {
		return false, err
	}
	result, err := s.exec(`
		UPDATE quiz_questions
		SET difficulty = ?, prompt = ?, choices = ?, answer = ?, reference = ?
		WHERE id = ?
	`, string(question.Difficulty), question.Prompt, choices, question.Answer, question.Reference, question.ID)
	if err != nil {
		return false, err
	}
	return rowWritten(result)
}

func (s *Store) UpdateOneWordClue(clue bible_lib.OneWordClue) (bool, error) {
	aliases, err := jsonText(orEmptySlice(clue.Aliases))
	if err != nil {
		return false, err
	}
	result, err := s.exec(`
		UPDATE one_word_clues
		SET difficulty = ?, word = ?, kind = ?, answer = ?, aliases = ?, reference = ?
		WHERE id = ?
	`, string(clue.Difficulty), clue.Word, clue.Kind, clue.Answer, aliases, clue.Reference, clue.ID)
	if err != nil {
		return false, err
	}
	return rowWritten(result)
}

// UpdatePassage replaces a passage, its texts, and its mistakes in one
// transaction.
func (s *Store) UpdatePassage(passage bible_lib.Passage) (bool, error) {
	tx, err := s.conn.DB.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	result, err := tx.Exec(s.rebind("UPDATE passages SET reference = ? WHERE id = ?"),
		passage.Reference, passage.ID)
	if err != nil {
		return false, err
	}
	written, err := rowWritten(result)
	if err != nil || !written {
		return written, err
	}

	if _, err := tx.Exec(s.rebind("DELETE FROM passage_texts WHERE passage_id = ?"), passage.ID); err != nil {
		return false, err
	}
	for _, level := range []bible_lib.Difficulty{bible_lib.Easy, bible_lib.Medium, bible_lib.Hard} {
		text, ok := passage.Texts[level]
		if !ok {
			continue
		}
		if _, err := tx.Exec(s.rebind(`
			INSERT INTO passage_texts (passage_id, difficulty, text) VALUES (?, ?, ?)
		`), passage.ID, string(level), text); err != nil {
			return false, err
		}
	}

	if _, err := tx.Exec(s.rebind("DELETE FROM passage_mistakes WHERE passage_id = ?"), passage.ID); err != nil {
		return false, err
	}
	for _, level := range []bible_lib.Difficulty{bible_lib.Easy, bible_lib.Medium, bible_lib.Hard} {
		mistakes := passage.Mistakes[level]
		for correct, wrong := range mistakes {
			if _, err := tx.Exec(s.rebind(`
				INSERT INTO passage_mistakes (passage_id, difficulty, correct_phrase, wrong_phrase) VALUES (?, ?, ?, ?)
			`), passage.ID, string(level), correct, wrong); err != nil {
				return false, err
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

func (s *Store) UpdateCapOrScriptureItem(item bible_lib.CapOrScriptureItem) (bool, error) {
	choices, err := jsonText(item.Choices)
	if err != nil {
		return false, err
	}
	scripture := 0
	if item.Scripture {
		scripture = 1
	}
	result, err := s.exec(`
		UPDATE cap_or_scripture_items
		SET difficulty = ?, reference = ?, text = ?, scripture = ?, choices = ?, explanation = ?
		WHERE id = ?
	`, string(item.Difficulty), item.Reference, item.Text, scripture, choices, item.Explanation, item.ID)
	if err != nil {
		return false, err
	}
	return rowWritten(result)
}

func (s *Store) UpdateWhoSaidQuestion(question bible_lib.WhoSaidQuestion) (bool, error) {
	choices, err := jsonText(question.Choices)
	if err != nil {
		return false, err
	}
	result, err := s.exec(`
		UPDATE who_said_questions
		SET difficulty = ?, line = ?, choices = ?, answer = ?, reference = ?
		WHERE id = ?
	`, string(question.Difficulty), question.Line, choices, question.Answer, question.Reference, question.ID)
	if err != nil {
		return false, err
	}
	return rowWritten(result)
}

func (s *Store) UpdateCrosswordPuzzle(puzzle bible_lib.CrosswordPuzzle) (bool, error) {
	grid, err := jsonText(puzzle.Grid)
	if err != nil {
		return false, err
	}

	tx, err := s.conn.DB.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	result, err := tx.Exec(s.rebind(`
		UPDATE crossword_puzzles
		SET difficulty = ?, size = ?, title = ?, reference = ?, grid = ?
		WHERE id = ?
	`), string(puzzle.Difficulty), puzzle.Size, puzzle.Title, puzzle.Reference, grid, puzzle.ID)
	if err != nil {
		return false, err
	}
	written, err := rowWritten(result)
	if err != nil || !written {
		return written, err
	}

	if _, err := tx.Exec(s.rebind("DELETE FROM crossword_clues WHERE puzzle_id = ?"), puzzle.ID); err != nil {
		return false, err
	}
	for _, clue := range puzzle.Clues {
		if _, err := tx.Exec(s.rebind(`
			INSERT INTO crossword_clues (puzzle_id, answer, clue, reference) VALUES (?, ?, ?, ?)
		`), puzzle.ID, clue.Answer, clue.Clue, clue.Reference); err != nil {
			return false, err
		}
	}

	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

func (s *Store) UpdateWordHuntPuzzle(puzzle bible_lib.WordHuntPuzzle) (bool, error) {
	grid, err := jsonText(puzzle.Grid)
	if err != nil {
		return false, err
	}

	tx, err := s.conn.DB.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	result, err := tx.Exec(s.rebind(`
		UPDATE word_hunt_puzzles
		SET difficulty = ?, size = ?, title = ?, grid = ?
		WHERE id = ?
	`), string(puzzle.Difficulty), puzzle.Size, puzzle.Title, grid, puzzle.ID)
	if err != nil {
		return false, err
	}
	written, err := rowWritten(result)
	if err != nil || !written {
		return written, err
	}

	if _, err := tx.Exec(s.rebind("DELETE FROM word_hunt_words WHERE puzzle_id = ?"), puzzle.ID); err != nil {
		return false, err
	}
	for _, word := range puzzle.Words {
		if _, err := tx.Exec(s.rebind(`
			INSERT INTO word_hunt_words (puzzle_id, answer, clue, reference) VALUES (?, ?, ?, ?)
		`), puzzle.ID, word.Answer, word.Clue, word.Reference); err != nil {
			return false, err
		}
	}

	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}
