package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"bible-quest/src/api"
	"bible-quest/src/auth"
	"bible-quest/src/store"

	constellation "github.com/RyannKim327/constellation"
)

type apiHandler func(*constellation.Request, constellation.Response)

// callAPI runs one handler against an httptest recorder and returns the status
// code, the decoded JSON body, and any cookies the handler set.
func callAPI(t *testing.T, handler apiHandler, method, path string, payload any, cookies []*http.Cookie) (int, map[string]any, []*http.Cookie) {
	t.Helper()

	var body *bytes.Reader
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal payload: %v", err)
		}
		body = bytes.NewReader(data)
	} else {
		body = bytes.NewReader(nil)
	}

	request := httptest.NewRequest(method, path, body)
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	recorder := httptest.NewRecorder()
	handler((*constellation.Request)(request), recorder)

	var result map[string]any
	if recorder.Body.Len() > 0 {
		if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
			t.Fatalf("decode result: %v", recorder.Body.String())
		}
	}
	return recorder.Code, result, recorder.Result().Cookies()
}

// loginFor signs in and returns the session cookies.
func loginFor(t *testing.T, username, password string) (int, []*http.Cookie) {
	t.Helper()

	code, _, cookies := callAPI(t, api.AuthLoginHandler, http.MethodPost, "/api/auth/login",
		map[string]string{"username": username, "password": password}, nil)
	return code, cookies
}

// newTestUser inserts an account with a hashed password through the store.
func newTestUser(t *testing.T, username, password, role string) {
	t.Helper()

	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	added, err := requireStore(t).AddUser(username, hash, role)
	if err != nil {
		t.Fatalf("add user: %v", err)
	}
	if !added {
		t.Fatalf("user %q was not added", username)
	}
}

func TestPasswordHashingUsesSalt(t *testing.T) {
	password := "12348765"

	first, err := auth.HashPassword(password)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	second, err := auth.HashPassword(password)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	if first == second {
		t.Error("the same password hashed to the same digest twice; the salt is not random")
	}
	if !auth.VerifyPassword(password, first) || !auth.VerifyPassword(password, second) {
		t.Error("the hashed password does not verify")
	}
	if auth.VerifyPassword("wrong password", first) {
		t.Error("a wrong password verified")
	}
	if auth.VerifyPassword(password, "garbage") || auth.VerifyPassword(password, "pbkdf2-sha256$0$!!$??") {
		t.Error("a malformed digest verified")
	}
}

func TestRegisterCreatesDefaultRoleAccount(t *testing.T) {
	code, result, cookies := callAPI(t, api.AuthRegisterHandler, http.MethodPost, "/api/auth/register",
		map[string]string{"username": "new-player", "password": "playerpass1"}, nil)
	if code != http.StatusOK {
		t.Fatalf("register status = %d, want 200", code)
	}
	if result["username"] != "new-player" || result["role"] != store.RoleUser {
		t.Errorf("register = %v, want the new user-role account", result)
	}
	if len(cookies) == 0 {
		t.Fatal("register did not sign the new account in")
	}

	// The session works right away.
	code, result, _ = callAPI(t, api.AuthMeHandler, http.MethodGet, "/api/auth/me", nil, cookies)
	if code != http.StatusOK || result["username"] != "new-player" || result["role"] != store.RoleUser {
		t.Errorf("me after register = %d %v, want 200 and the new account", code, result)
	}

	// The account can also sign in from scratch with the same password.
	if code, _ = loginFor(t, "new-player", "playerpass1"); code != http.StatusOK {
		t.Errorf("login after register status = %d, want 200", code)
	}

	// A taken username is refused.
	code, _, _ = callAPI(t, api.AuthRegisterHandler, http.MethodPost, "/api/auth/register",
		map[string]string{"username": "new-player", "password": "anotherpass1"}, nil)
	if code != http.StatusConflict {
		t.Errorf("duplicate username status = %d, want 409", code)
	}

	// Registration never creates admins.
	code, _, _ = callAPI(t, api.AdminAddCrosswordHandler, http.MethodPost, "/api/admin/games/crossword",
		testCrosswordPayload("new-player-grid"), cookies)
	if code != http.StatusForbidden {
		t.Errorf("registered account admin status = %d, want 403", code)
	}

	// Weak usernames and passwords are refused.
	for _, payload := range []map[string]string{
		{"username": "ab", "password": "playerpass1"},
		{"username": "has space", "password": "playerpass1"},
		{"username": "valid-name", "password": "short"},
	} {
		code, _, _ = callAPI(t, api.AuthRegisterHandler, http.MethodPost, "/api/auth/register", payload, nil)
		if code != http.StatusBadRequest {
			t.Errorf("register %v status = %d, want 400", payload, code)
		}
	}
}

func TestLoginAndSession(t *testing.T) {
	// The seeded admin account signs in with the password from the seed file.
	code, cookies := loginFor(t, "worksinshadow", "12348765")
	if code != http.StatusOK {
		t.Fatalf("admin login status = %d, want 200", code)
	}
	if len(cookies) == 0 {
		t.Fatal("login did not set a session cookie")
	}

	code, result, _ := callAPI(t, api.AuthMeHandler, http.MethodGet, "/api/auth/me", nil, cookies)
	if code != http.StatusOK {
		t.Fatalf("me status = %d, want 200", code)
	}
	if result["username"] != "worksinshadow" || result["role"] != store.RoleAdmin {
		t.Errorf("me = %v, want the admin account", result)
	}

	// A forged or missing cookie is not a session.
	code, _, _ = callAPI(t, api.AuthMeHandler, http.MethodGet, "/api/auth/me", nil, nil)
	if code != http.StatusUnauthorized {
		t.Errorf("anonymous me status = %d, want 401", code)
	}

	forged := &http.Cookie{Name: auth.CookieName, Value: cookies[0].Value + "tampered"}
	code, _, _ = callAPI(t, api.AuthMeHandler, http.MethodGet, "/api/auth/me", nil, []*http.Cookie{forged})
	if code != http.StatusUnauthorized {
		t.Errorf("tampered cookie status = %d, want 401", code)
	}

	// Signing out clears the cookie.
	code, _, _ = callAPI(t, api.AuthLogoutHandler, http.MethodPost, "/api/auth/logout", nil, cookies)
	if code != http.StatusOK {
		t.Fatalf("logout status = %d, want 200", code)
	}

	// Wrong credentials are rejected without saying which part was wrong.
	code, _ = loginFor(t, "worksinshadow", "not-the-password")
	if code != http.StatusUnauthorized {
		t.Errorf("wrong password status = %d, want 401", code)
	}
	code, _ = loginFor(t, "nobody", "12348765")
	if code != http.StatusUnauthorized {
		t.Errorf("unknown user status = %d, want 401", code)
	}
}

func TestChangePasswordVerifiesCurrentPassword(t *testing.T) {
	newTestUser(t, "changer", "oldpassword1", store.RoleUser)

	code, cookies := loginFor(t, "changer", "oldpassword1")
	if code != http.StatusOK {
		t.Fatalf("login status = %d, want 200", code)
	}

	// The current password must be correct.
	code, _, _ = callAPI(t, api.ChangePasswordHandler, http.MethodPost, "/api/account/change-password",
		map[string]string{"current_password": "wrong", "new_password": "newpassword1"}, cookies)
	if code != http.StatusForbidden {
		t.Errorf("wrong current password status = %d, want 403", code)
	}

	// The new password must be long enough.
	code, _, _ = callAPI(t, api.ChangePasswordHandler, http.MethodPost, "/api/account/change-password",
		map[string]string{"current_password": "oldpassword1", "new_password": "short"}, cookies)
	if code != http.StatusBadRequest {
		t.Errorf("short new password status = %d, want 400", code)
	}

	// Changing without signing in is refused.
	code, _, _ = callAPI(t, api.ChangePasswordHandler, http.MethodPost, "/api/account/change-password",
		map[string]string{"current_password": "oldpassword1", "new_password": "newpassword1"}, nil)
	if code != http.StatusUnauthorized {
		t.Errorf("anonymous change status = %d, want 401", code)
	}

	// The real change: the response re-issues the session with the new token
	// version, and the old cookie stops working.
	code, _, newCookies := callAPI(t, api.ChangePasswordHandler, http.MethodPost, "/api/account/change-password",
		map[string]string{"current_password": "oldpassword1", "new_password": "newpassword1"}, cookies)
	if code != http.StatusOK {
		t.Fatalf("change password status = %d, want 200", code)
	}

	code, _, _ = callAPI(t, api.AuthMeHandler, http.MethodGet, "/api/auth/me", nil, cookies)
	if code != http.StatusUnauthorized {
		t.Errorf("old session after change status = %d, want 401", code)
	}

	code, result, _ := callAPI(t, api.AuthMeHandler, http.MethodGet, "/api/auth/me", nil, newCookies)
	if code != http.StatusOK || result["username"] != "changer" {
		t.Errorf("new session after change = %d %v, want 200 and the changer account", code, result)
	}

	if code, _ = loginFor(t, "changer", "oldpassword1"); code != http.StatusUnauthorized {
		t.Errorf("old password login status = %d, want 401", code)
	}
	if code, _ = loginFor(t, "changer", "newpassword1"); code != http.StatusOK {
		t.Errorf("new password login status = %d, want 200", code)
	}
}

// testCrosswordPayload is a minimal valid 2x2 crossword: every two-letter run
// is its own answer.
func testCrosswordPayload(id string) map[string]any {
	return map[string]any{
		"id":         id,
		"difficulty": "easy",
		"title":      "Test Grid",
		"reference":  "Test 1:1",
		"size":       2,
		"grid":       [][]string{{"A", "B"}, {"C", "D"}},
		"clues": []map[string]string{
			{"answer": "AB", "clue": "First row.", "reference": "Test 1:1"},
			{"answer": "CD", "clue": "Second row.", "reference": "Test 1:1"},
			{"answer": "AC", "clue": "First column.", "reference": "Test 1:1"},
			{"answer": "BD", "clue": "Second column.", "reference": "Test 1:1"},
		},
	}
}

func TestAdminGameEndpointsRequireAdmin(t *testing.T) {
	newTestUser(t, "player-one", "playerpassword", store.RoleUser)

	// Anonymous callers are told to sign in.
	code, _, _ := callAPI(t, api.AdminAddCrosswordHandler, http.MethodPost, "/api/admin/games/crossword",
		testCrosswordPayload("anon-grid"), nil)
	if code != http.StatusUnauthorized {
		t.Errorf("anonymous admin status = %d, want 401", code)
	}

	// Signed-in non-admins are refused.
	_, cookies := loginFor(t, "player-one", "playerpassword")
	code, _, _ = callAPI(t, api.AdminAddCrosswordHandler, http.MethodPost, "/api/admin/games/crossword",
		testCrosswordPayload("player-grid"), cookies)
	if code != http.StatusForbidden {
		t.Errorf("player admin status = %d, want 403", code)
	}
}

func TestAdminAddCrosswordAndQuiz(t *testing.T) {
	_, cookies := loginFor(t, "worksinshadow", "12348765")

	// Remove the test rows afterwards so the seeded-data tests stay pristine.
	defer func() {
		s := requireStore(t)
		s.DB().Exec("DELETE FROM crossword_clues WHERE puzzle_id = ?", "test-grid")
		s.DB().Exec("DELETE FROM crossword_puzzles WHERE id = ?", "test-grid")
		s.DB().Exec("DELETE FROM quiz_questions WHERE id = ?", "test-question")
	}()

	code, _, _ := callAPI(t, api.AdminAddCrosswordHandler, http.MethodPost, "/api/admin/games/crossword",
		testCrosswordPayload("test-grid"), cookies)
	if code != http.StatusOK {
		t.Fatalf("add crossword status = %d, want 200", code)
	}

	// The new crossword is immediately part of the game.
	puzzle, ok := api.CrosswordPuzzleByID("easy/test-grid")
	if !ok {
		t.Fatal("the added crossword is not served")
	}
	if puzzle.Title != "Test Grid" || puzzle.Rows != 2 || puzzle.Cols != 2 {
		t.Errorf("added puzzle = %+v", puzzle)
	}

	code, result, _ := callAPI(t, api.CrosswordCheckHandler, http.MethodPost, "/api/crossword",
		map[string]any{"id": "easy/test-grid", "grid": [][]string{{"A", "B"}, {"C", "D"}}}, nil)
	if code != http.StatusOK || result["correct"] != true {
		t.Errorf("solving the added crossword = %d %v, want 200 and correct", code, result)
	}

	// The same id cannot be added twice.
	code, _, _ = callAPI(t, api.AdminAddCrosswordHandler, http.MethodPost, "/api/admin/games/crossword",
		testCrosswordPayload("test-grid"), cookies)
	if code != http.StatusConflict {
		t.Errorf("duplicate crossword status = %d, want 409", code)
	}

	// A grid whose clues do not match is rejected before it is stored.
	bad := testCrosswordPayload("bad-grid")
	bad["clues"] = []map[string]string{
		{"answer": "ZZ", "clue": "Does not appear.", "reference": "Test 1:1"},
	}
	code, _, _ = callAPI(t, api.AdminAddCrosswordHandler, http.MethodPost, "/api/admin/games/crossword", bad, cookies)
	if code != http.StatusBadRequest {
		t.Errorf("bad crossword status = %d, want 400", code)
	}

	// Quiz questions follow the same flow.
	code, _, _ = callAPI(t, api.AdminAddQuizHandler, http.MethodPost, "/api/admin/games/quiz",
		map[string]any{
			"id":         "test-question",
			"difficulty": "medium",
			"prompt":     "What is the test question?",
			"choices":    []string{"Alpha", "Beta"},
			"answer":     1,
			"reference":  "Test 2:2",
		}, cookies)
	if code != http.StatusOK {
		t.Fatalf("add quiz status = %d, want 200", code)
	}

	question, ok := api.QuizRoundByID("medium/test-question")
	if !ok || question.Prompt != "What is the test question?" {
		t.Errorf("the added quiz question is not served: %+v", question)
	}

	code, _, _ = callAPI(t, api.AdminAddQuizHandler, http.MethodPost, "/api/admin/games/quiz",
		map[string]any{
			"id":         "test-question",
			"difficulty": "medium",
			"prompt":     "Duplicate?",
			"choices":    []string{"Alpha", "Beta"},
			"answer":     0,
			"reference":  "Test 2:2",
		}, cookies)
	if code != http.StatusConflict {
		t.Errorf("duplicate quiz status = %d, want 409", code)
	}

	// An answer index outside the choices is rejected.
	code, _, _ = callAPI(t, api.AdminAddQuizHandler, http.MethodPost, "/api/admin/games/quiz",
		map[string]any{
			"id":         "out-of-range",
			"difficulty": "medium",
			"prompt":     "Bad index?",
			"choices":    []string{"Alpha", "Beta"},
			"answer":     7,
			"reference":  "Test 2:2",
		}, cookies)
	if code != http.StatusBadRequest {
		t.Errorf("out-of-range answer status = %d, want 400", code)
	}
}
