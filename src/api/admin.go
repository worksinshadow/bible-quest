package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"bible-quest/src/auth"
	bible_lib "bible-quest/src/lib"
	"bible-quest/src/store"

	constellation "github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/middleware"
)

// The endpoints below let an admin add game data for each category. Every
// payload mirrors the shape of the seeded data in migrations/, so an existing
// row (for example the "in-the-beginning" crossword) is the reference for the
// JSON to send. All of them require the admin role.

var gameIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

var AdminAddQuiz = constellation.Endpoint{
	Path:   "/api/admin/games/quiz",
	Method: constellation.POST,
	Handler: constellation.HandlerSetup{
		Api: adminAddQuizHandler,
	},
}

var AdminAddOneWord = constellation.Endpoint{
	Path:   "/api/admin/games/one-word",
	Method: constellation.POST,
	Handler: constellation.HandlerSetup{
		Api: adminAddOneWordHandler,
	},
}

var AdminAddPassage = constellation.Endpoint{
	Path:   "/api/admin/games/guess-the-mistake",
	Method: constellation.POST,
	Handler: constellation.HandlerSetup{
		Api: adminAddPassageHandler,
	},
}

var AdminAddCapOrScripture = constellation.Endpoint{
	Path:   "/api/admin/games/cap-or-scripture",
	Method: constellation.POST,
	Handler: constellation.HandlerSetup{
		Api: adminAddCapOrScriptureHandler,
	},
}

var AdminAddWhoSaid = constellation.Endpoint{
	Path:   "/api/admin/games/who-said",
	Method: constellation.POST,
	Handler: constellation.HandlerSetup{
		Api: adminAddWhoSaidHandler,
	},
}

var AdminAddCrossword = constellation.Endpoint{
	Path:   "/api/admin/games/crossword",
	Method: constellation.POST,
	Handler: constellation.HandlerSetup{
		Api: adminAddCrosswordHandler,
	},
}

var AdminAddWordHunt = constellation.Endpoint{
	Path:   "/api/admin/games/word-hunt",
	Method: constellation.POST,
	Handler: constellation.HandlerSetup{
		Api: adminAddWordHuntHandler,
	},
}

// requireAdmin verifies the request belongs to a signed-in admin account. It
// writes the error reply itself and reports whether the caller may continue.
func requireAdmin(r *constellation.Request, w constellation.Response) bool {
	s, err := currentStore()
	if err != nil {
		sendDatabaseError(w, "Accounts are unreachable right now. Try again soon.")
		return false
	}

	user, _, err := auth.Authenticate(asHTTPRequest(r), s)
	if err != nil {
		sendDatabaseError(w, "Accounts are unreachable right now. Try again soon.")
		return false
	}
	if user == nil {
		w.WriteHeader(http.StatusUnauthorized)
		middleware.SendApi(w, map[string]any{
			"message": "Sign in with an admin account to manage game data.",
		})
		return false
	}
	if user.Role != store.RoleAdmin {
		w.WriteHeader(http.StatusForbidden)
		middleware.SendApi(w, map[string]any{
			"message": "Admin rights are required to add game data.",
		})
		return false
	}
	return true
}

func adminDecode(w constellation.Response, r *constellation.Request, target any) bool {
	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		adminReject(w, "That game data could not be read. Send it as JSON.")
		return false
	}
	return true
}

func adminReject(w constellation.Response, message string) {
	w.WriteHeader(http.StatusBadRequest)
	middleware.SendApi(w, map[string]any{
		"message": message,
	})
}

func adminDuplicate(w constellation.Response, id string) {
	w.WriteHeader(http.StatusConflict)
	middleware.SendApi(w, map[string]any{
		"message": "A game data entry with the id \"" + id + "\" already exists.",
	})
}

func adminAccepted(w constellation.Response, level difficulty, id string) {
	middleware.SendApi(w, map[string]any{
		"ok":      true,
		"id":      roundKey(level, id),
		"message": "Game data added.",
	})
}

// adminDifficulty parses the difficulty field of an admin payload.
func adminDifficulty(w constellation.Response, value, what string) (difficulty, bool) {
	level, ok := parseDifficulty(strings.TrimSpace(value))
	if !ok {
		adminReject(w, what+" difficulty must be easy, medium, or hard.")
	}
	return level, ok
}

// adminID validates the id field of an admin payload.
func adminID(w constellation.Response, value, what string) (string, bool) {
	id := strings.TrimSpace(value)
	if !gameIDPattern.MatchString(id) {
		adminReject(w, what+" id must use lowercase letters, numbers, and hyphens (up to 64 characters).")
		return "", false
	}
	return id, true
}

type adminQuizPayload struct {
	ID         string   `json:"id"`
	Difficulty string   `json:"difficulty"`
	Prompt     string   `json:"prompt"`
	Choices    []string `json:"choices"`
	Answer     int      `json:"answer"`
	Reference  string   `json:"reference"`
}

func adminAddQuizHandler(r *constellation.Request, w constellation.Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if !requireAdmin(r, w) {
		return
	}

	var payload adminQuizPayload
	if !adminDecode(w, r, &payload) {
		return
	}

	id, ok := adminID(w, payload.ID, "Quiz question")
	if !ok {
		return
	}
	level, ok := adminDifficulty(w, payload.Difficulty, "Quiz question")
	if !ok {
		return
	}
	if strings.TrimSpace(payload.Prompt) == "" {
		adminReject(w, "The quiz question needs a prompt.")
		return
	}
	if strings.TrimSpace(payload.Reference) == "" {
		adminReject(w, "The quiz question needs a reference.")
		return
	}
	if err := validateChoices(payload.Choices, payload.Answer); err != nil {
		adminReject(w, err.Error())
		return
	}

	s, err := currentStore()
	if err != nil {
		sendDatabaseError(w, "The database is not available.")
		return
	}

	added, err := s.AddQuizQuestion(bible_lib.QuizQuestion{
		ID:         id,
		Difficulty: level,
		Prompt:     strings.TrimSpace(payload.Prompt),
		Choices:    trimAll(payload.Choices),
		Answer:     payload.Answer,
		Reference:  strings.TrimSpace(payload.Reference),
	})
	if err != nil {
		sendDatabaseError(w, "The question could not be stored. Try again soon.")
		return
	}
	if !added {
		adminDuplicate(w, id)
		return
	}
	adminAccepted(w, level, id)
}

type adminOneWordPayload struct {
	ID         string   `json:"id"`
	Difficulty string   `json:"difficulty"`
	Word       string   `json:"word"`
	Kind       string   `json:"kind"`
	Answer     string   `json:"answer"`
	Aliases    []string `json:"aliases"`
	Reference  string   `json:"reference"`
}

func adminAddOneWordHandler(r *constellation.Request, w constellation.Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if !requireAdmin(r, w) {
		return
	}

	var payload adminOneWordPayload
	if !adminDecode(w, r, &payload) {
		return
	}

	id, ok := adminID(w, payload.ID, "One Word clue")
	if !ok {
		return
	}
	level, ok := adminDifficulty(w, payload.Difficulty, "One Word clue")
	if !ok {
		return
	}
	if len(strings.Fields(payload.Word)) != 1 {
		adminReject(w, "The One Word clue word must be a single word.")
		return
	}
	kind := strings.TrimSpace(payload.Kind)
	if kind != bible_lib.OneWordCharacter && kind != bible_lib.OneWordBook {
		adminReject(w, "The One Word kind must be \"character\" or \"book\".")
		return
	}
	if strings.TrimSpace(payload.Answer) == "" {
		adminReject(w, "The One Word clue needs an answer.")
		return
	}
	if strings.TrimSpace(payload.Reference) == "" {
		adminReject(w, "The One Word clue needs a reference.")
		return
	}

	s, err := currentStore()
	if err != nil {
		sendDatabaseError(w, "The database is not available.")
		return
	}

	added, err := s.AddOneWordClue(bible_lib.OneWordClue{
		ID:         id,
		Difficulty: level,
		Word:       strings.TrimSpace(payload.Word),
		Kind:       kind,
		Answer:     strings.TrimSpace(payload.Answer),
		Aliases:    trimAll(payload.Aliases),
		Reference:  strings.TrimSpace(payload.Reference),
	})
	if err != nil {
		sendDatabaseError(w, "The clue could not be stored. Try again soon.")
		return
	}
	if !added {
		adminDuplicate(w, id)
		return
	}
	adminAccepted(w, level, id)
}

type adminPassagePayload struct {
	ID        string                       `json:"id"`
	Reference string                       `json:"reference"`
	Texts     map[string]string            `json:"texts"`
	Mistakes  map[string]map[string]string `json:"mistakes"`
}

func adminAddPassageHandler(r *constellation.Request, w constellation.Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if !requireAdmin(r, w) {
		return
	}

	var payload adminPassagePayload
	if !adminDecode(w, r, &payload) {
		return
	}

	id, ok := adminID(w, payload.ID, "Passage")
	if !ok {
		return
	}
	if strings.TrimSpace(payload.Reference) == "" {
		adminReject(w, "The passage needs a reference.")
		return
	}

	passage := bible_lib.Passage{
		ID:        id,
		Reference: strings.TrimSpace(payload.Reference),
		Texts:     bible_lib.PassageTexts{},
		Mistakes:  bible_lib.PassageMistakes{},
	}

	for _, level := range difficulties {
		text := strings.TrimSpace(payload.Texts[string(level)])
		if text == "" {
			adminReject(w, "The passage needs a "+string(level)+" text.")
			return
		}
		passage.Texts[level] = text
	}

	for rawLevel, mistakes := range payload.Mistakes {
		level, ok := parseDifficulty(strings.TrimSpace(rawLevel))
		if !ok {
			adminReject(w, "Mistake difficulty \""+rawLevel+"\" must be easy, medium, or hard.")
			return
		}
		if passage.Mistakes[level] == nil {
			passage.Mistakes[level] = make(map[string]string)
		}
		for wrong, correction := range mistakes {
			wrong = strings.TrimSpace(wrong)
			correction = strings.TrimSpace(correction)
			if wrong == "" || correction == "" {
				adminReject(w, "Mistake phrases and their corrections cannot be empty.")
				return
			}
			if _, _, found := findMistake(correction, strings.Fields(passage.Texts[level])); !found {
				adminReject(w, "The correction \""+correction+"\" does not appear in the "+string(level)+" text.")
				return
			}
			passage.Mistakes[level][wrong] = correction
		}
	}

	s, err := currentStore()
	if err != nil {
		sendDatabaseError(w, "The database is not available.")
		return
	}

	added, err := s.AddPassage(passage)
	if err != nil {
		sendDatabaseError(w, "The passage could not be stored. Try again soon.")
		return
	}
	if !added {
		adminDuplicate(w, id)
		return
	}
	middleware.SendApi(w, map[string]any{
		"ok":      true,
		"id":      id,
		"message": "Passage added to Guess the Mistake.",
	})
}

type adminCapOrScripturePayload struct {
	ID          string   `json:"id"`
	Difficulty  string   `json:"difficulty"`
	Reference   string   `json:"reference"`
	Text        string   `json:"text"`
	Scripture   bool     `json:"scripture"`
	Choices     []string `json:"choices"`
	Explanation string   `json:"explanation"`
}

func adminAddCapOrScriptureHandler(r *constellation.Request, w constellation.Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if !requireAdmin(r, w) {
		return
	}

	var payload adminCapOrScripturePayload
	if !adminDecode(w, r, &payload) {
		return
	}

	id, ok := adminID(w, payload.ID, "Cap or Scripture item")
	if !ok {
		return
	}
	level, ok := adminDifficulty(w, payload.Difficulty, "Cap or Scripture item")
	if !ok {
		return
	}
	if strings.TrimSpace(payload.Text) == "" {
		adminReject(w, "The round needs a passage text.")
		return
	}

	item := bible_lib.CapOrScriptureItem{
		ID:          id,
		Difficulty:  level,
		Reference:   strings.TrimSpace(payload.Reference),
		Text:        strings.TrimSpace(payload.Text),
		Scripture:   payload.Scripture,
		Choices:     trimAll(payload.Choices),
		Explanation: strings.TrimSpace(payload.Explanation),
	}

	if item.Scripture {
		if item.Reference == "" {
			adminReject(w, "A scripture round needs its reference.")
			return
		}
		if !containsChoice(item.Choices, item.Reference) {
			adminReject(w, "The choices must include the reference \""+item.Reference+"\".")
			return
		}
	} else {
		if item.Explanation == "" {
			adminReject(w, "A cap round needs an explanation of why it is not Scripture.")
			return
		}
		if !containsChoice(item.Choices, capAnswer) {
			adminReject(w, "The choices must include \""+capAnswer+"\".")
			return
		}
	}
	if err := validateChoices(item.Choices, -1); err != nil {
		adminReject(w, err.Error())
		return
	}

	s, err := currentStore()
	if err != nil {
		sendDatabaseError(w, "The database is not available.")
		return
	}

	added, err := s.AddCapOrScriptureItem(item)
	if err != nil {
		sendDatabaseError(w, "The item could not be stored. Try again soon.")
		return
	}
	if !added {
		adminDuplicate(w, id)
		return
	}
	adminAccepted(w, level, id)
}

type adminWhoSaidPayload struct {
	ID         string   `json:"id"`
	Difficulty string   `json:"difficulty"`
	Line       string   `json:"line"`
	Choices    []string `json:"choices"`
	Answer     int      `json:"answer"`
	Reference  string   `json:"reference"`
}

func adminAddWhoSaidHandler(r *constellation.Request, w constellation.Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if !requireAdmin(r, w) {
		return
	}

	var payload adminWhoSaidPayload
	if !adminDecode(w, r, &payload) {
		return
	}

	id, ok := adminID(w, payload.ID, "Who Said question")
	if !ok {
		return
	}
	level, ok := adminDifficulty(w, payload.Difficulty, "Who Said question")
	if !ok {
		return
	}
	if strings.TrimSpace(payload.Line) == "" {
		adminReject(w, "The question needs a line.")
		return
	}
	if strings.TrimSpace(payload.Reference) == "" {
		adminReject(w, "The question needs a reference.")
		return
	}
	if err := validateChoices(payload.Choices, payload.Answer); err != nil {
		adminReject(w, err.Error())
		return
	}

	s, err := currentStore()
	if err != nil {
		sendDatabaseError(w, "The database is not available.")
		return
	}

	added, err := s.AddWhoSaidQuestion(bible_lib.WhoSaidQuestion{
		ID:         id,
		Difficulty: level,
		Line:       strings.TrimSpace(payload.Line),
		Choices:    trimAll(payload.Choices),
		Answer:     payload.Answer,
		Reference:  strings.TrimSpace(payload.Reference),
	})
	if err != nil {
		sendDatabaseError(w, "The question could not be stored. Try again soon.")
		return
	}
	if !added {
		adminDuplicate(w, id)
		return
	}
	adminAccepted(w, level, id)
}

type adminCluePayload struct {
	Answer    string `json:"answer"`
	Clue      string `json:"clue"`
	Reference string `json:"reference"`
}

type adminCrosswordPayload struct {
	ID         string             `json:"id"`
	Difficulty string             `json:"difficulty"`
	Title      string             `json:"title"`
	Reference  string             `json:"reference"`
	Size       int                `json:"size"`
	Grid       [][]string         `json:"grid"`
	Clues      []adminCluePayload `json:"clues"`
}

func adminAddCrosswordHandler(r *constellation.Request, w constellation.Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if !requireAdmin(r, w) {
		return
	}

	var payload adminCrosswordPayload
	if !adminDecode(w, r, &payload) {
		return
	}

	id, ok := adminID(w, payload.ID, "Crossword")
	if !ok {
		return
	}
	level, ok := adminDifficulty(w, payload.Difficulty, "Crossword")
	if !ok {
		return
	}
	if strings.TrimSpace(payload.Title) == "" {
		adminReject(w, "The crossword needs a title.")
		return
	}
	if strings.TrimSpace(payload.Reference) == "" {
		adminReject(w, "The crossword needs a reference.")
		return
	}
	if len(payload.Clues) == 0 {
		adminReject(w, "The crossword needs at least one clue.")
		return
	}

	definition := bible_lib.CrosswordPuzzle{
		ID:         id,
		Difficulty: level,
		Size:       payload.Size,
		Title:      strings.TrimSpace(payload.Title),
		Reference:  strings.TrimSpace(payload.Reference),
		Grid:       payload.Grid,
	}
	if definition.Size == 0 {
		definition.Size = bible_lib.CrosswordSize[level]
	}
	for _, clue := range payload.Clues {
		definition.Clues = append(definition.Clues, bible_lib.CrosswordClue{
			Answer:    strings.TrimSpace(clue.Answer),
			Clue:      strings.TrimSpace(clue.Clue),
			Reference: strings.TrimSpace(clue.Reference),
		})
	}

	// buildCrossword validates the grid, the size, and every clue against the
	// grid, exactly like the round builder does when a player starts a round.
	if _, err := buildCrossword(definition); err != nil {
		adminReject(w, "The crossword was rejected: "+err.Error())
		return
	}

	s, err := currentStore()
	if err != nil {
		sendDatabaseError(w, "The database is not available.")
		return
	}

	added, err := s.AddCrosswordPuzzle(definition)
	if err != nil {
		sendDatabaseError(w, "The crossword could not be stored. Try again soon.")
		return
	}
	if !added {
		adminDuplicate(w, id)
		return
	}
	adminAccepted(w, level, id)
}

type adminWordHuntPayload struct {
	ID         string             `json:"id"`
	Difficulty string             `json:"difficulty"`
	Title      string             `json:"title"`
	Size       int                `json:"size"`
	Grid       [][]string         `json:"grid"`
	Words      []adminCluePayload `json:"words"`
}

func adminAddWordHuntHandler(r *constellation.Request, w constellation.Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if !requireAdmin(r, w) {
		return
	}

	var payload adminWordHuntPayload
	if !adminDecode(w, r, &payload) {
		return
	}

	id, ok := adminID(w, payload.ID, "Word hunt")
	if !ok {
		return
	}
	level, ok := adminDifficulty(w, payload.Difficulty, "Word hunt")
	if !ok {
		return
	}
	if strings.TrimSpace(payload.Title) == "" {
		adminReject(w, "The word hunt needs a title.")
		return
	}
	if len(payload.Words) == 0 {
		adminReject(w, "The word hunt needs at least one hidden word.")
		return
	}

	definition := bible_lib.WordHuntPuzzle{
		ID:         id,
		Difficulty: level,
		Size:       payload.Size,
		Title:      strings.TrimSpace(payload.Title),
		Grid:       payload.Grid,
	}
	if definition.Size == 0 {
		definition.Size = bible_lib.WordHuntSize[level]
	}
	for _, word := range payload.Words {
		definition.Words = append(definition.Words, bible_lib.WordHuntWord{
			Answer:    strings.TrimSpace(word.Answer),
			Clue:      strings.TrimSpace(word.Clue),
			Reference: strings.TrimSpace(word.Reference),
		})
	}

	// buildWordHunt checks that every word is hidden in the grid exactly once.
	// Blank cells are filled randomly, so retry on a duplicate placement
	// before rejecting the data.
	var buildErr error
	for attempt := 0; attempt < 3; attempt++ {
		_, buildErr = buildWordHunt(definition)
		if buildErr == nil || !strings.Contains(buildErr.Error(), "appears more than once") {
			break
		}
	}
	if buildErr != nil {
		adminReject(w, "The word hunt was rejected: "+buildErr.Error())
		return
	}

	s, err := currentStore()
	if err != nil {
		sendDatabaseError(w, "The database is not available.")
		return
	}

	added, err := s.AddWordHuntPuzzle(definition)
	if err != nil {
		sendDatabaseError(w, "The word hunt could not be stored. Try again soon.")
		return
	}
	if !added {
		adminDuplicate(w, id)
		return
	}
	adminAccepted(w, level, id)
}

// validateChoices checks that a choice list is playable. When answer is 0 or
// greater it must also point at one of the choices; pass -1 to skip that.
func validateChoices(choices []string, answer int) error {
	trimmed := trimAll(choices)
	if len(trimmed) < 2 {
		return errors.New("send at least two choices")
	}
	for _, choice := range trimmed {
		if choice == "" {
			return errors.New("choices cannot be empty")
		}
	}
	seen := make(map[string]bool, len(trimmed))
	for _, choice := range trimmed {
		key := normalizeAnswer(choice)
		if seen[key] {
			return errors.New("choices must not repeat: \"" + choice + "\"")
		}
		seen[key] = true
	}
	if answer >= 0 && answer >= len(trimmed) {
		return errors.New("the answer index must point at one of the choices")
	}
	return nil
}

func containsChoice(choices []string, wanted string) bool {
	for _, choice := range choices {
		if normalizeAnswer(choice) == normalizeAnswer(wanted) {
			return true
		}
	}
	return false
}

func trimAll(values []string) []string {
	trimmed := make([]string, 0, len(values))
	for _, value := range values {
		trimmed = append(trimmed, strings.TrimSpace(value))
	}
	return trimmed
}
