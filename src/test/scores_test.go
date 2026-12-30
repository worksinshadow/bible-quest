package test

import (
	"net/http"
	"testing"

	"bible-quest/src/api"
	"bible-quest/src/store"
)

// answerQuizRound fetches one quiz round of the given difficulty and submits
// an answer, returning the round id. When wantCorrect is false the submitted
// answer is a wrong choice.
func answerQuizRound(t *testing.T, level api.Difficulty, wantCorrect bool, cookies []*http.Cookie) string {
	t.Helper()

	code, round, _ := callAPI(t, api.QuizRoundHandler, http.MethodGet, "/api/quiz?difficulty="+string(level), nil, nil)
	if code != http.StatusOK {
		t.Fatalf("quiz round status = %d, want 200", code)
	}
	id, _ := round["id"].(string)
	if id == "" {
		t.Fatal("quiz round has no id")
	}

	stored, ok := api.QuizRoundByID(id)
	if !ok {
		t.Fatalf("round %q is not indexed", id)
	}

	answer := stored.Choices[stored.Answer]
	if !wantCorrect {
		for _, choice := range stored.Choices {
			if choice != answer {
				answer = choice
				break
			}
		}
	}

	code, result, _ := callAPI(t, api.QuizCheckHandler, http.MethodPost, "/api/quiz",
		map[string]string{"id": id, "answer": answer}, cookies)
	if code != http.StatusOK {
		t.Fatalf("quiz check status = %d, want 200", code)
	}
	if result["correct"] != wantCorrect {
		t.Errorf("correct = %v, want %v", result["correct"], wantCorrect)
	}
	return id
}

// submitQuizAnswer re-sends one specific answer for a round.
func submitQuizAnswer(t *testing.T, id, answer string, cookies []*http.Cookie) {
	t.Helper()

	code, result, _ := callAPI(t, api.QuizCheckHandler, http.MethodPost, "/api/quiz",
		map[string]string{"id": id, "answer": answer}, cookies)
	if code != http.StatusOK {
		t.Fatalf("quiz check status = %d, want 200", code)
	}
	if result["correct"] != true {
		t.Errorf("re-submitted answer was not correct: %v", result)
	}
}

func fetchScores(t *testing.T, cookies []*http.Cookie) map[string]any {
	t.Helper()

	code, result, _ := callAPI(t, api.AccountScoresHandler, http.MethodGet, "/api/account/scores", nil, cookies)
	if code != http.StatusOK {
		t.Fatalf("scores status = %d, want 200", code)
	}
	return result
}

// findScoreRow returns the row of a scores list whose matchKey equals
// matchValue.
func findScoreRow(t *testing.T, result map[string]any, listKey, matchKey, matchValue string) map[string]any {
	t.Helper()

	rows, _ := result[listKey].([]any)
	for _, raw := range rows {
		row, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if row[matchKey] == matchValue {
			return row
		}
	}
	t.Fatalf("no %s row with %s=%q in %v", listKey, matchKey, matchValue, result[listKey])
	return nil
}

func TestScoresRequireSignIn(t *testing.T) {
	code, _, _ := callAPI(t, api.AccountScoresHandler, http.MethodGet, "/api/account/scores", nil, nil)
	if code != http.StatusUnauthorized {
		t.Errorf("anonymous scores status = %d, want 401", code)
	}
}

func TestSolvePointsAreRecordedAndShown(t *testing.T) {
	newTestUser(t, "scorer", "scorerpass1", store.RoleUser)
	code, cookies := loginFor(t, "scorer", "scorerpass1")
	if code != http.StatusOK {
		t.Fatalf("login status = %d, want 200", code)
	}

	// A correct answer while signed out changes nothing.
	answerQuizRound(t, api.DifficultyEasy, true, nil)

	result := fetchScores(t, cookies)
	if result["total_points"] != float64(0) || result["total_solved"] != float64(0) {
		t.Fatalf("a fresh account should have no points: %v", result)
	}

	// The first easy solve earns 10 points.
	firstID := answerQuizRound(t, api.DifficultyEasy, true, cookies)
	result = fetchScores(t, cookies)
	if result["total_points"] != float64(10) || result["total_solved"] != float64(1) {
		t.Errorf("after one easy solve: points = %v, solved = %v, want 10 and 1", result["total_points"], result["total_solved"])
	}

	easy := findScoreRow(t, result, "by_difficulty", "difficulty", "easy")
	if easy["solved"] != float64(1) || easy["points"] != float64(10) {
		t.Errorf("easy row = %v, want 1 solved and 10 points", easy)
	}
	quiz := findScoreRow(t, result, "by_game", "game", "quiz")
	if quiz["name"] != "Bible Quiz" || quiz["solved"] != float64(1) || quiz["points"] != float64(10) {
		t.Errorf("quiz row = %v, want Bible Quiz with 1 solved and 10 points", quiz)
	}

	// Solving the same round again never pays twice.
	stored, ok := api.QuizRoundByID(firstID)
	if !ok {
		t.Fatalf("round %q is not indexed", firstID)
	}
	submitQuizAnswer(t, firstID, stored.Choices[stored.Answer], cookies)
	result = fetchScores(t, cookies)
	if result["total_points"] != float64(10) || result["total_solved"] != float64(1) {
		t.Errorf("a repeat solve awarded extra points: %v", result)
	}

	// A hard solve adds 30 more.
	answerQuizRound(t, api.DifficultyHard, true, cookies)
	result = fetchScores(t, cookies)
	if result["total_points"] != float64(40) || result["total_solved"] != float64(2) {
		t.Errorf("after one easy and one hard solve: points = %v, solved = %v, want 40 and 2", result["total_points"], result["total_solved"])
	}
	hard := findScoreRow(t, result, "by_difficulty", "difficulty", "hard")
	if hard["solved"] != float64(1) || hard["points"] != float64(30) {
		t.Errorf("hard row = %v, want 1 solved and 30 points", hard)
	}

	// Wrong answers award nothing.
	answerQuizRound(t, api.DifficultyMedium, false, cookies)
	result = fetchScores(t, cookies)
	if result["total_points"] != float64(40) || result["total_solved"] != float64(2) {
		t.Errorf("a wrong answer changed the totals: %v", result)
	}
}

func TestCrosswordSolveAwardsPoints(t *testing.T) {
	newTestUser(t, "solver", "solverpass1", store.RoleUser)
	_, cookies := loginFor(t, "solver", "solverpass1")

	code, round, _ := callAPI(t, api.CrosswordRoundHandler, http.MethodGet, "/api/crossword?difficulty=medium", nil, nil)
	if code != http.StatusOK {
		t.Fatalf("crossword round status = %d, want 200", code)
	}
	id, _ := round["id"].(string)

	stored, ok := api.CrosswordPuzzleByID(id)
	if !ok {
		t.Fatalf("puzzle %q is not indexed", id)
	}

	// A wrong grid earns nothing.
	wrong := cloneCrosswordGrid(stored.Grid)
	changed := false
	for r := 0; r < stored.Rows && !changed; r++ {
		for c := 0; c < stored.Cols; c++ {
			if stored.Layout[r][c] != 1 {
				continue
			}
			if wrong[r][c] == "Q" {
				wrong[r][c] = "Z"
			} else {
				wrong[r][c] = "Q"
			}
			changed = true
			break
		}
	}
	if !changed {
		t.Fatal("puzzle has no editable cells")
	}

	code, result, _ := callAPI(t, api.CrosswordCheckHandler, http.MethodPost, "/api/crossword",
		map[string]any{"id": id, "grid": wrong}, cookies)
	if code != http.StatusOK || result["correct"] != false {
		t.Fatalf("wrong grid = %d %v, want 200 and correct=false", code, result)
	}

	scores := fetchScores(t, cookies)
	if scores["total_points"] != float64(0) {
		t.Errorf("a wrong grid awarded points: %v", scores)
	}

	// The real solution earns the medium prize.
	code, result, _ = callAPI(t, api.CrosswordCheckHandler, http.MethodPost, "/api/crossword",
		map[string]any{"id": id, "grid": stored.Grid}, cookies)
	if code != http.StatusOK || result["correct"] != true {
		t.Fatalf("solution = %d %v, want 200 and correct=true", code, result)
	}

	scores = fetchScores(t, cookies)
	if scores["total_points"] != float64(20) || scores["total_solved"] != float64(1) {
		t.Errorf("after one medium crossword: points = %v, solved = %v, want 20 and 1", scores["total_points"], scores["total_solved"])
	}
	crossword := findScoreRow(t, scores, "by_game", "game", "crossword")
	if crossword["name"] != "Crossword" || crossword["points"] != float64(20) {
		t.Errorf("crossword row = %v, want Crossword with 20 points", crossword)
	}
}
