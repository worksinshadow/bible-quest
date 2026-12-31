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

// The endpoints below let admins manage the game data for each category from
// the database: list every entry, add a new one, or update an existing one so
// a mistake can be fixed at any time. Every payload mirrors the shape of the
// seeded data in migrations/, so an existing row (for example the
// "in-the-beginning" crossword) is the reference for the JSON to send. All of
// them require the admin role.

var gameIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

var AdminAddQuiz = constellation.Endpoint{
	Path:   "/api/admin/games/quiz",
	Method: constellation.POST,
	Handler: constellation.HandlerSetup{
		Api: adminAddQuizHandler,
	},
}

var AdminUpdateQuiz = constellation.Endpoint{
	Path:   "/api/admin/games/quiz",
	Method: constellation.PUT,
	Handler: constellation.HandlerSetup{
		Api: adminUpdateQuizHandler,
	},
}

var AdminListQuiz = constellation.Endpoint{
	Path:   "/api/admin/games/quiz",
	Method: constellation.GET,
	Handler: constellation.HandlerSetup{
		Api: adminListQuizHandler,
	},
}

var AdminAddOneWord = constellation.Endpoint{
	Path:   "/api/admin/games/one-word",
	Method: constellation.POST,
	Handler: constellation.HandlerSetup{
		Api: adminAddOneWordHandler,
	},
}

var AdminUpdateOneWord = constellation.Endpoint{
	Path:   "/api/admin/games/one-word",
	Method: constellation.PUT,
	Handler: constellation.HandlerSetup{
		Api: adminUpdateOneWordHandler,
	},
}

var AdminListOneWord = constellation.Endpoint{
	Path:   "/api/admin/games/one-word",
	Method: constellation.GET,
	Handler: constellation.HandlerSetup{
		Api: adminListOneWordHandler,
	},
}

var AdminAddPassage = constellation.Endpoint{
	Path:   "/api/admin/games/guess-the-mistake",
	Method: constellation.POST,
	Handler: constellation.HandlerSetup{
		Api: adminAddPassageHandler,
	},
}

var AdminUpdatePassage = constellation.Endpoint{
	Path:   "/api/admin/games/guess-the-mistake",
	Method: constellation.PUT,
	Handler: constellation.HandlerSetup{
		Api: adminUpdatePassageHandler,
	},
}

var AdminListPassage = constellation.Endpoint{
	Path:   "/api/admin/games/guess-the-mistake",
	Method: constellation.GET,
	Handler: constellation.HandlerSetup{
		Api: adminListPassageHandler,
	},
}

var AdminAddCapOrScripture = constellation.Endpoint{
	Path:   "/api/admin/games/cap-or-scripture",
	Method: constellation.POST,
	Handler: constellation.HandlerSetup{
		Api: adminAddCapOrScriptureHandler,
	},
}

var AdminUpdateCapOrScripture = constellation.Endpoint{
	Path:   "/api/admin/games/cap-or-scripture",
	Method: constellation.PUT,
	Handler: constellation.HandlerSetup{
		Api: adminUpdateCapOrScriptureHandler,
	},
}

var AdminListCapOrScripture = constellation.Endpoint{
	Path:   "/api/admin/games/cap-or-scripture",
	Method: constellation.GET,
	Handler: constellation.HandlerSetup{
		Api: adminListCapOrScriptureHandler,
	},
}

var AdminAddWhoSaid = constellation.Endpoint{
	Path:   "/api/admin/games/who-said",
	Method: constellation.POST,
	Handler: constellation.HandlerSetup{
		Api: adminAddWhoSaidHandler,
	},
}

var AdminUpdateWhoSaid = constellation.Endpoint{
	Path:   "/api/admin/games/who-said",
	Method: constellation.PUT,
	Handler: constellation.HandlerSetup{
		Api: adminUpdateWhoSaidHandler,
	},
}

var AdminListWhoSaid = constellation.Endpoint{
	Path:   "/api/admin/games/who-said",
	Method: constellation.GET,
	Handler: constellation.HandlerSetup{
		Api: adminListWhoSaidHandler,
	},
}

var AdminAddCrossword = constellation.Endpoint{
	Path:   "/api/admin/games/crossword",
	Method: constellation.POST,
	Handler: constellation.HandlerSetup{
		Api: adminAddCrosswordHandler,
	},
}

var AdminUpdateCrossword = constellation.Endpoint{
	Path:   "/api/admin/games/crossword",
	Method: constellation.PUT,
	Handler: constellation.HandlerSetup{
		Api: adminUpdateCrosswordHandler,
	},
}

var AdminListCrossword = constellation.Endpoint{
	Path:   "/api/admin/games/crossword",
	Method: constellation.GET,
	Handler: constellation.HandlerSetup{
		Api: adminListCrosswordHandler,
	},
}

var AdminAddWordHunt = constellation.Endpoint{
	Path:   "/api/admin/games/word-hunt",
	Method: constellation.POST,
	Handler: constellation.HandlerSetup{
		Api: adminAddWordHuntHandler,
	},
}

var AdminUpdateWordHunt = constellation.Endpoint{
	Path:   "/api/admin/games/word-hunt",
	Method: constellation.PUT,
	Handler: constellation.HandlerSetup{
		Api: adminUpdateWordHuntHandler,
	},
}

var AdminListWordHunt = constellation.Endpoint{
	Path:   "/api/admin/games/word-hunt",
	Method: constellation.GET,
	Handler: constellation.HandlerSetup{
		Api: adminListWordHuntHandler,
	},
}

// requireStaff verifies the request belongs to a signed-in moderator or
// admin. It writes the error reply itself and reports whether the caller may
// continue. User management has a stricter check in users.go.
func requireStaff(r *constellation.Request, w constellation.Response) bool {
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
			"message": "Sign in with a staff account to manage game data.",
		})
		return false
	}
	if !store.RoleAtLeast(user.Role, store.RoleModerator) {
		w.WriteHeader(http.StatusForbidden)
		middleware.SendApi(w, map[string]any{
			"message": "Moderator or admin rights are required to manage game data.",
		})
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

// adminGameConfig wires one category into the shared save handler: how its
// payload is decoded, validated, added, and updated.
type adminGameConfig[Payload, Item any] struct {
	decode   func(constellation.Response, *constellation.Request) (Payload, bool)
	validate func(Payload) (Item, string)
	add      func(*store.Store, Item) (bool, error)
	update   func(*store.Store, Item) (bool, error)
	id       func(Item) string
	roundKey func(Item) string
	thing    string
}

// adminSaveGame serves both the add (POST) and the update (PUT) endpoints of
// one category. Validation is identical for both, so a fix can never sneak
// past the checks that guard new data.
func adminSaveGame[Payload, Item any](w constellation.Response, r *constellation.Request, config adminGameConfig[Payload, Item], doUpdate bool) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if !requireStaff(r, w) {
		return
	}

	payload, ok := config.decode(w, r)
	if !ok {
		return
	}
	item, message := config.validate(payload)
	if message != "" {
		adminReject(w, message)
		return
	}

	s, err := currentStore()
	if err != nil {
		sendDatabaseError(w, "The database is not available.")
		return
	}

	if doUpdate {
		updated, err := config.update(s, item)
		if err != nil {
			sendDatabaseError(w, "The "+config.thing+" could not be stored. Try again soon.")
			return
		}
		if !updated {
			w.WriteHeader(http.StatusNotFound)
			middleware.SendApi(w, map[string]any{
				"message": "A " + config.thing + " with that id does not exist.",
			})
			return
		}
		middleware.SendApi(w, map[string]any{
			"ok":      true,
			"id":      config.roundKey(item),
			"message": "Game data updated.",
		})
		return
	}

	added, err := config.add(s, item)
	if err != nil {
		sendDatabaseError(w, "The "+config.thing+" could not be stored. Try again soon.")
		return
	}
	if !added {
		adminDuplicate(w, config.id(item))
		return
	}
	middleware.SendApi(w, map[string]any{
		"ok":      true,
		"id":      config.roundKey(item),
		"message": "Game data added.",
	})
}

// adminListGames serves one GET list endpoint: every stored entry of a
// category, in the same payload shape the add and update endpoints accept.
func adminListGames(w constellation.Response, r *constellation.Request, load func(*store.Store) (any, error)) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if !requireStaff(r, w) {
		return
	}

	s, err := currentStore()
	if err != nil {
		sendDatabaseError(w, "The database is not available.")
		return
	}
	items, err := load(s)
	if err != nil {
		sendDatabaseError(w, "The game data could not be loaded. Try again soon.")
		return
	}
	middleware.SendApi(w, map[string]any{
		"items": items,
	})
}

// adminDecodeInto reads a JSON payload of type P, writing the rejection.
func adminDecodeInto[P any](w constellation.Response, r *constellation.Request) (P, bool) {
	var payload P
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		adminReject(w, "That game data could not be read. Send it as JSON.")
		var zero P
		return zero, false
	}
	return payload, true
}

// adminDifficultyID and adminGameID validate the shared id and difficulty
// fields of an admin payload.
func adminGameID(value, what string) (string, string) {
	id := strings.TrimSpace(value)
	if !gameIDPattern.MatchString(id) {
		return "", what + " id must use lowercase letters, numbers, and hyphens (up to 64 characters)."
	}
	return id, ""
}

func adminGameDifficulty(value, what string) (difficulty, string) {
	level, ok := parseDifficulty(strings.TrimSpace(value))
	if !ok {
		return "", what + " difficulty must be easy, medium, or hard."
	}
	return level, ""
}

// ---------------------------------------------------------------------------
// Bible Quiz
// ---------------------------------------------------------------------------

type adminQuizPayload struct {
	ID         string   `json:"id"`
	Difficulty string   `json:"difficulty"`
	Prompt     string   `json:"prompt"`
	Choices    []string `json:"choices"`
	Answer     int      `json:"answer"`
	Reference  string   `json:"reference"`
}

func quizFromPayload(payload adminQuizPayload) (bible_lib.QuizQuestion, string) {
	id, message := adminGameID(payload.ID, "Quiz question")
	if message != "" {
		return bible_lib.QuizQuestion{}, message
	}
	level, message := adminGameDifficulty(payload.Difficulty, "Quiz question")
	if message != "" {
		return bible_lib.QuizQuestion{}, message
	}
	if strings.TrimSpace(payload.Prompt) == "" {
		return bible_lib.QuizQuestion{}, "The quiz question needs a prompt."
	}
	if strings.TrimSpace(payload.Reference) == "" {
		return bible_lib.QuizQuestion{}, "The quiz question needs a reference."
	}
	if err := validateChoices(payload.Choices, payload.Answer); err != nil {
		return bible_lib.QuizQuestion{}, err.Error()
	}
	return bible_lib.QuizQuestion{
		ID:         id,
		Difficulty: level,
		Prompt:     strings.TrimSpace(payload.Prompt),
		Choices:    trimAll(payload.Choices),
		Answer:     payload.Answer,
		Reference:  strings.TrimSpace(payload.Reference),
	}, ""
}

var quizConfig = adminGameConfig[adminQuizPayload, bible_lib.QuizQuestion]{
	decode:   adminDecodeInto[adminQuizPayload],
	validate: quizFromPayload,
	add:      (*store.Store).AddQuizQuestion,
	update:   (*store.Store).UpdateQuizQuestion,
	id:       func(question bible_lib.QuizQuestion) string { return question.ID },
	roundKey: func(question bible_lib.QuizQuestion) string {
		return roundKey(question.Difficulty, question.ID)
	},
	thing: "quiz question",
}

func adminAddQuizHandler(r *constellation.Request, w constellation.Response) {
	adminSaveGame(w, r, quizConfig, false)
}

func adminUpdateQuizHandler(r *constellation.Request, w constellation.Response) {
	adminSaveGame(w, r, quizConfig, true)
}

func adminListQuizHandler(r *constellation.Request, w constellation.Response) {
	adminListGames(w, r, func(s *store.Store) (any, error) {
		questions, err := s.QuizQuestions()
		if err != nil {
			return nil, err
		}
		items := make([]adminQuizPayload, 0, len(questions))
		for _, question := range questions {
			items = append(items, adminQuizPayload{
				ID:         question.ID,
				Difficulty: string(question.Difficulty),
				Prompt:     question.Prompt,
				Choices:    question.Choices,
				Answer:     question.Answer,
				Reference:  question.Reference,
			})
		}
		return items, nil
	})
}

// ---------------------------------------------------------------------------
// One Word
// ---------------------------------------------------------------------------

type adminOneWordPayload struct {
	ID         string   `json:"id"`
	Difficulty string   `json:"difficulty"`
	Word       string   `json:"word"`
	Kind       string   `json:"kind"`
	Answer     string   `json:"answer"`
	Aliases    []string `json:"aliases"`
	Reference  string   `json:"reference"`
}

func oneWordFromPayload(payload adminOneWordPayload) (bible_lib.OneWordClue, string) {
	id, message := adminGameID(payload.ID, "One Word clue")
	if message != "" {
		return bible_lib.OneWordClue{}, message
	}
	level, message := adminGameDifficulty(payload.Difficulty, "One Word clue")
	if message != "" {
		return bible_lib.OneWordClue{}, message
	}
	if len(strings.Fields(payload.Word)) != 1 {
		return bible_lib.OneWordClue{}, "The One Word clue word must be a single word."
	}
	kind := strings.TrimSpace(payload.Kind)
	if kind != bible_lib.OneWordCharacter && kind != bible_lib.OneWordBook {
		return bible_lib.OneWordClue{}, "The One Word kind must be \"character\" or \"book\"."
	}
	if strings.TrimSpace(payload.Answer) == "" {
		return bible_lib.OneWordClue{}, "The One Word clue needs an answer."
	}
	if strings.TrimSpace(payload.Reference) == "" {
		return bible_lib.OneWordClue{}, "The One Word clue needs a reference."
	}
	return bible_lib.OneWordClue{
		ID:         id,
		Difficulty: level,
		Word:       strings.TrimSpace(payload.Word),
		Kind:       kind,
		Answer:     strings.TrimSpace(payload.Answer),
		Aliases:    trimAll(payload.Aliases),
		Reference:  strings.TrimSpace(payload.Reference),
	}, ""
}

var oneWordConfig = adminGameConfig[adminOneWordPayload, bible_lib.OneWordClue]{
	decode:   adminDecodeInto[adminOneWordPayload],
	validate: oneWordFromPayload,
	add:      (*store.Store).AddOneWordClue,
	update:   (*store.Store).UpdateOneWordClue,
	id:       func(clue bible_lib.OneWordClue) string { return clue.ID },
	roundKey: func(clue bible_lib.OneWordClue) string {
		return roundKey(clue.Difficulty, clue.ID)
	},
	thing: "One Word clue",
}

func adminAddOneWordHandler(r *constellation.Request, w constellation.Response) {
	adminSaveGame(w, r, oneWordConfig, false)
}

func adminUpdateOneWordHandler(r *constellation.Request, w constellation.Response) {
	adminSaveGame(w, r, oneWordConfig, true)
}

func adminListOneWordHandler(r *constellation.Request, w constellation.Response) {
	adminListGames(w, r, func(s *store.Store) (any, error) {
		clues, err := s.OneWordClues()
		if err != nil {
			return nil, err
		}
		items := make([]adminOneWordPayload, 0, len(clues))
		for _, clue := range clues {
			items = append(items, adminOneWordPayload{
				ID:         clue.ID,
				Difficulty: string(clue.Difficulty),
				Word:       clue.Word,
				Kind:       clue.Kind,
				Answer:     clue.Answer,
				Aliases:    clue.Aliases,
				Reference:  clue.Reference,
			})
		}
		return items, nil
	})
}

// ---------------------------------------------------------------------------
// Guess the Mistake
// ---------------------------------------------------------------------------

// adminPassagePayload mirrors the passage shape. mistakes maps each
// difficulty to phrase pairs: the key is the CORRECT phrase (the one found in
// the passage text) and the value is the WRONG phrase the player sees.
type adminPassagePayload struct {
	ID        string                       `json:"id"`
	Reference string                       `json:"reference"`
	Texts     map[string]string            `json:"texts"`
	Mistakes  map[string]map[string]string `json:"mistakes"`
}

func passageFromPayload(payload adminPassagePayload) (bible_lib.Passage, string) {
	id, message := adminGameID(payload.ID, "Passage")
	if message != "" {
		return bible_lib.Passage{}, message
	}
	if strings.TrimSpace(payload.Reference) == "" {
		return bible_lib.Passage{}, "The passage needs a reference."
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
			return bible_lib.Passage{}, "The passage needs a " + string(level) + " text."
		}
		passage.Texts[level] = text
	}

	for rawLevel, mistakes := range payload.Mistakes {
		level, ok := parseDifficulty(strings.TrimSpace(rawLevel))
		if !ok {
			return bible_lib.Passage{}, "Mistake difficulty \"" + rawLevel + "\" must be easy, medium, or hard."
		}
		if passage.Mistakes[level] == nil {
			passage.Mistakes[level] = make(map[string]string)
		}
		for correct, wrong := range mistakes {
			correct = strings.TrimSpace(correct)
			wrong = strings.TrimSpace(wrong)
			if correct == "" || wrong == "" {
				return bible_lib.Passage{}, "Mistake phrases and their corrections cannot be empty."
			}
			// The correct phrase must appear in the text; the wrong phrase is
			// the replacement the player sees.
			if _, _, found := findMistake(correct, strings.Fields(passage.Texts[level])); !found {
				return bible_lib.Passage{}, "The phrase \"" + correct + "\" does not appear in the " + string(level) + " text."
			}
			passage.Mistakes[level][correct] = wrong
		}
	}

	return passage, ""
}

var passageConfig = adminGameConfig[adminPassagePayload, bible_lib.Passage]{
	decode:   adminDecodeInto[adminPassagePayload],
	validate: passageFromPayload,
	add:      (*store.Store).AddPassage,
	update:   (*store.Store).UpdatePassage,
	id:       func(passage bible_lib.Passage) string { return passage.ID },
	roundKey: func(passage bible_lib.Passage) string { return passage.ID },
	thing:    "passage",
}

func adminAddPassageHandler(r *constellation.Request, w constellation.Response) {
	adminSaveGame(w, r, passageConfig, false)
}

func adminUpdatePassageHandler(r *constellation.Request, w constellation.Response) {
	adminSaveGame(w, r, passageConfig, true)
}

func adminListPassageHandler(r *constellation.Request, w constellation.Response) {
	adminListGames(w, r, func(s *store.Store) (any, error) {
		passages, err := s.Passages()
		if err != nil {
			return nil, err
		}
		items := make([]adminPassagePayload, 0, len(passages))
		for _, passage := range passages {
			item := adminPassagePayload{
				ID:        passage.ID,
				Reference: passage.Reference,
				Texts:     make(map[string]string, len(passage.Texts)),
				Mistakes:  make(map[string]map[string]string, len(passage.Mistakes)),
			}
			for level, text := range passage.Texts {
				item.Texts[string(level)] = text
			}
			for level, pairs := range passage.Mistakes {
				converted := make(map[string]string, len(pairs))
				for correct, wrong := range pairs {
					converted[correct] = wrong
				}
				item.Mistakes[string(level)] = converted
			}
			items = append(items, item)
		}
		return items, nil
	})
}

// ---------------------------------------------------------------------------
// Cap or Scripture
// ---------------------------------------------------------------------------

type adminCapOrScripturePayload struct {
	ID          string   `json:"id"`
	Difficulty  string   `json:"difficulty"`
	Reference   string   `json:"reference"`
	Text        string   `json:"text"`
	Scripture   bool     `json:"scripture"`
	Choices     []string `json:"choices"`
	Explanation string   `json:"explanation"`
}

func capOrScriptureFromPayload(payload adminCapOrScripturePayload) (bible_lib.CapOrScriptureItem, string) {
	id, message := adminGameID(payload.ID, "Cap or Scripture item")
	if message != "" {
		return bible_lib.CapOrScriptureItem{}, message
	}
	level, message := adminGameDifficulty(payload.Difficulty, "Cap or Scripture item")
	if message != "" {
		return bible_lib.CapOrScriptureItem{}, message
	}
	if strings.TrimSpace(payload.Text) == "" {
		return bible_lib.CapOrScriptureItem{}, "The round needs a passage text."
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
			return bible_lib.CapOrScriptureItem{}, "A scripture round needs its reference."
		}
		if !containsChoice(item.Choices, item.Reference) {
			return bible_lib.CapOrScriptureItem{}, "The choices must include the reference \"" + item.Reference + "\"."
		}
	} else {
		if item.Explanation == "" {
			return bible_lib.CapOrScriptureItem{}, "A cap round needs an explanation of why it is not Scripture."
		}
		if !containsChoice(item.Choices, capAnswer) {
			return bible_lib.CapOrScriptureItem{}, "The choices must include \"" + capAnswer + "\"."
		}
	}
	if err := validateChoices(item.Choices, -1); err != nil {
		return bible_lib.CapOrScriptureItem{}, err.Error()
	}
	return item, ""
}

var capOrScriptureConfig = adminGameConfig[adminCapOrScripturePayload, bible_lib.CapOrScriptureItem]{
	decode:   adminDecodeInto[adminCapOrScripturePayload],
	validate: capOrScriptureFromPayload,
	add:      (*store.Store).AddCapOrScriptureItem,
	update:   (*store.Store).UpdateCapOrScriptureItem,
	id:       func(item bible_lib.CapOrScriptureItem) string { return item.ID },
	roundKey: func(item bible_lib.CapOrScriptureItem) string {
		return roundKey(item.Difficulty, item.ID)
	},
	thing: "Cap or Scripture item",
}

func adminAddCapOrScriptureHandler(r *constellation.Request, w constellation.Response) {
	adminSaveGame(w, r, capOrScriptureConfig, false)
}

func adminUpdateCapOrScriptureHandler(r *constellation.Request, w constellation.Response) {
	adminSaveGame(w, r, capOrScriptureConfig, true)
}

func adminListCapOrScriptureHandler(r *constellation.Request, w constellation.Response) {
	adminListGames(w, r, func(s *store.Store) (any, error) {
		items0, err := s.CapOrScriptureItems()
		if err != nil {
			return nil, err
		}
		items := make([]adminCapOrScripturePayload, 0, len(items0))
		for _, item := range items0 {
			items = append(items, adminCapOrScripturePayload{
				ID:          item.ID,
				Difficulty:  string(item.Difficulty),
				Reference:   item.Reference,
				Text:        item.Text,
				Scripture:   item.Scripture,
				Choices:     item.Choices,
				Explanation: item.Explanation,
			})
		}
		return items, nil
	})
}

// ---------------------------------------------------------------------------
// Who Said This Line?
// ---------------------------------------------------------------------------

type adminWhoSaidPayload struct {
	ID         string   `json:"id"`
	Difficulty string   `json:"difficulty"`
	Line       string   `json:"line"`
	Choices    []string `json:"choices"`
	Answer     int      `json:"answer"`
	Reference  string   `json:"reference"`
}

func whoSaidFromPayload(payload adminWhoSaidPayload) (bible_lib.WhoSaidQuestion, string) {
	id, message := adminGameID(payload.ID, "Who Said question")
	if message != "" {
		return bible_lib.WhoSaidQuestion{}, message
	}
	level, message := adminGameDifficulty(payload.Difficulty, "Who Said question")
	if message != "" {
		return bible_lib.WhoSaidQuestion{}, message
	}
	if strings.TrimSpace(payload.Line) == "" {
		return bible_lib.WhoSaidQuestion{}, "The question needs a line."
	}
	if strings.TrimSpace(payload.Reference) == "" {
		return bible_lib.WhoSaidQuestion{}, "The question needs a reference."
	}
	if err := validateChoices(payload.Choices, payload.Answer); err != nil {
		return bible_lib.WhoSaidQuestion{}, err.Error()
	}
	return bible_lib.WhoSaidQuestion{
		ID:         id,
		Difficulty: level,
		Line:       strings.TrimSpace(payload.Line),
		Choices:    trimAll(payload.Choices),
		Answer:     payload.Answer,
		Reference:  strings.TrimSpace(payload.Reference),
	}, ""
}

var whoSaidConfig = adminGameConfig[adminWhoSaidPayload, bible_lib.WhoSaidQuestion]{
	decode:   adminDecodeInto[adminWhoSaidPayload],
	validate: whoSaidFromPayload,
	add:      (*store.Store).AddWhoSaidQuestion,
	update:   (*store.Store).UpdateWhoSaidQuestion,
	id:       func(question bible_lib.WhoSaidQuestion) string { return question.ID },
	roundKey: func(question bible_lib.WhoSaidQuestion) string {
		return roundKey(question.Difficulty, question.ID)
	},
	thing: "Who Said question",
}

func adminAddWhoSaidHandler(r *constellation.Request, w constellation.Response) {
	adminSaveGame(w, r, whoSaidConfig, false)
}

func adminUpdateWhoSaidHandler(r *constellation.Request, w constellation.Response) {
	adminSaveGame(w, r, whoSaidConfig, true)
}

func adminListWhoSaidHandler(r *constellation.Request, w constellation.Response) {
	adminListGames(w, r, func(s *store.Store) (any, error) {
		questions, err := s.WhoSaidQuestions()
		if err != nil {
			return nil, err
		}
		items := make([]adminWhoSaidPayload, 0, len(questions))
		for _, question := range questions {
			items = append(items, adminWhoSaidPayload{
				ID:         question.ID,
				Difficulty: string(question.Difficulty),
				Line:       question.Line,
				Choices:    question.Choices,
				Answer:     question.Answer,
				Reference:  question.Reference,
			})
		}
		return items, nil
	})
}

// ---------------------------------------------------------------------------
// Crossword
// ---------------------------------------------------------------------------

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

func crosswordFromPayload(payload adminCrosswordPayload) (bible_lib.CrosswordPuzzle, string) {
	id, message := adminGameID(payload.ID, "Crossword")
	if message != "" {
		return bible_lib.CrosswordPuzzle{}, message
	}
	level, message := adminGameDifficulty(payload.Difficulty, "Crossword")
	if message != "" {
		return bible_lib.CrosswordPuzzle{}, message
	}
	if strings.TrimSpace(payload.Title) == "" {
		return bible_lib.CrosswordPuzzle{}, "The crossword needs a title."
	}
	if strings.TrimSpace(payload.Reference) == "" {
		return bible_lib.CrosswordPuzzle{}, "The crossword needs a reference."
	}
	if len(payload.Clues) == 0 {
		return bible_lib.CrosswordPuzzle{}, "The crossword needs at least one clue."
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
		return bible_lib.CrosswordPuzzle{}, "The crossword was rejected: " + err.Error()
	}
	return definition, ""
}

var crosswordConfig = adminGameConfig[adminCrosswordPayload, bible_lib.CrosswordPuzzle]{
	decode:   adminDecodeInto[adminCrosswordPayload],
	validate: crosswordFromPayload,
	add:      (*store.Store).AddCrosswordPuzzle,
	update:   (*store.Store).UpdateCrosswordPuzzle,
	id:       func(puzzle bible_lib.CrosswordPuzzle) string { return puzzle.ID },
	roundKey: func(puzzle bible_lib.CrosswordPuzzle) string {
		return roundKey(puzzle.Difficulty, puzzle.ID)
	},
	thing: "crossword",
}

func adminAddCrosswordHandler(r *constellation.Request, w constellation.Response) {
	adminSaveGame(w, r, crosswordConfig, false)
}

func adminUpdateCrosswordHandler(r *constellation.Request, w constellation.Response) {
	adminSaveGame(w, r, crosswordConfig, true)
}

func adminListCrosswordHandler(r *constellation.Request, w constellation.Response) {
	adminListGames(w, r, func(s *store.Store) (any, error) {
		puzzles, err := s.CrosswordPuzzles()
		if err != nil {
			return nil, err
		}
		items := make([]adminCrosswordPayload, 0, len(puzzles))
		for _, puzzle := range puzzles {
			item := adminCrosswordPayload{
				ID:         puzzle.ID,
				Difficulty: string(puzzle.Difficulty),
				Title:      puzzle.Title,
				Reference:  puzzle.Reference,
				Size:       puzzle.Size,
				Grid:       puzzle.Grid,
			}
			for _, clue := range puzzle.Clues {
				item.Clues = append(item.Clues, adminCluePayload{
					Answer:    clue.Answer,
					Clue:      clue.Clue,
					Reference: clue.Reference,
				})
			}
			items = append(items, item)
		}
		return items, nil
	})
}

// ---------------------------------------------------------------------------
// Word Hunt
// ---------------------------------------------------------------------------

type adminWordHuntPayload struct {
	ID         string             `json:"id"`
	Difficulty string             `json:"difficulty"`
	Title      string             `json:"title"`
	Size       int                `json:"size"`
	Grid       [][]string         `json:"grid"`
	Words      []adminCluePayload `json:"words"`
}

func wordHuntFromPayload(payload adminWordHuntPayload) (bible_lib.WordHuntPuzzle, string) {
	id, message := adminGameID(payload.ID, "Word hunt")
	if message != "" {
		return bible_lib.WordHuntPuzzle{}, message
	}
	level, message := adminGameDifficulty(payload.Difficulty, "Word hunt")
	if message != "" {
		return bible_lib.WordHuntPuzzle{}, message
	}
	if strings.TrimSpace(payload.Title) == "" {
		return bible_lib.WordHuntPuzzle{}, "The word hunt needs a title."
	}
	if len(payload.Words) == 0 {
		return bible_lib.WordHuntPuzzle{}, "The word hunt needs at least one hidden word."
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
		return bible_lib.WordHuntPuzzle{}, "The word hunt was rejected: " + buildErr.Error()
	}
	return definition, ""
}

var wordHuntConfig = adminGameConfig[adminWordHuntPayload, bible_lib.WordHuntPuzzle]{
	decode:   adminDecodeInto[adminWordHuntPayload],
	validate: wordHuntFromPayload,
	add:      (*store.Store).AddWordHuntPuzzle,
	update:   (*store.Store).UpdateWordHuntPuzzle,
	id:       func(puzzle bible_lib.WordHuntPuzzle) string { return puzzle.ID },
	roundKey: func(puzzle bible_lib.WordHuntPuzzle) string {
		return roundKey(puzzle.Difficulty, puzzle.ID)
	},
	thing: "word hunt",
}

func adminAddWordHuntHandler(r *constellation.Request, w constellation.Response) {
	adminSaveGame(w, r, wordHuntConfig, false)
}

func adminUpdateWordHuntHandler(r *constellation.Request, w constellation.Response) {
	adminSaveGame(w, r, wordHuntConfig, true)
}

func adminListWordHuntHandler(r *constellation.Request, w constellation.Response) {
	adminListGames(w, r, func(s *store.Store) (any, error) {
		puzzles, err := s.WordHuntPuzzles()
		if err != nil {
			return nil, err
		}
		items := make([]adminWordHuntPayload, 0, len(puzzles))
		for _, puzzle := range puzzles {
			item := adminWordHuntPayload{
				ID:         puzzle.ID,
				Difficulty: string(puzzle.Difficulty),
				Title:      puzzle.Title,
				Size:       puzzle.Size,
				Grid:       puzzle.Grid,
			}
			for _, word := range puzzle.Words {
				item.Words = append(item.Words, adminCluePayload{
					Answer:    word.Answer,
					Clue:      word.Clue,
					Reference: word.Reference,
				})
			}
			items = append(items, item)
		}
		return items, nil
	})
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
