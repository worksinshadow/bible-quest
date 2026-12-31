package main

import (
	"embed"
	"log"
	"os"
	"strings"

	constellation "github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/middleware"
	"github.com/RyannKim327/constellation/status"

	"bible-quest/src/api"
	"bible-quest/src/auth"
	"bible-quest/src/store"
	"bible-quest/src/web"
)

// StaticFS contains the assets under static, embedded at build time.
//
//go:embed all:static
var StaticFS embed.FS

// migrationsFS contains the SQL migrations under migrations/, embedded at
// build time so the app can bring its own database up to date on start.
//
//go:embed all:migrations
var migrationsFS embed.FS

func main() {
	loadEnvFile(".env")

	constellation.SetErrorPages(constellation.ErrorPages{
		NotFound:  status.Status404,
		Forbidden: status.Status403,
	})

	// The database URL lives in PGS_URL (see .env). constellation.SetDatabase
	// makes it available to the db package used by src/store.
	constellation.SetDatabase(os.Getenv("PGS_URL"))

	appStore, err := store.Open()
	if err != nil {
		log.Printf("warning: database unavailable (%v); games and accounts stay offline until it is reachable", err)
	} else {
		if err := appStore.Migrate(migrationsFS, "migrations"); err != nil {
			log.Fatalf("database migration failed: %v", err)
		}
		store.SetDefault(appStore)
	}

	// Wire the framework's permission checks to the session cookie so future
	// protected pages can use constellation.Authenticated / .Authorized.
	middleware.AuthenticatedCheck = auth.IsAuthenticatedRequest
	middleware.AuthorizedCheck = auth.IsStaffRequest

	constellation.AddEndpoint(web.Index)
	constellation.AddEndpoint(web.GuessTheMistake)
	constellation.AddEndpoint(web.Quiz)
	constellation.AddEndpoint(web.OneWord)
	constellation.AddEndpoint(web.CapOrScripture)
	constellation.AddEndpoint(web.WhoSaid)
	constellation.AddEndpoint(web.Crossword)
	constellation.AddEndpoint(web.WordHunt)
	constellation.AddEndpoint(web.Login)
	constellation.AddEndpoint(web.Register)
	constellation.AddEndpoint(web.Account)
	constellation.AddEndpoint(api.GuessTheMistakePassage)
	constellation.AddEndpoint(api.GuessTheMistakeCheck)
	constellation.AddEndpoint(api.QuizRound)
	constellation.AddEndpoint(api.QuizCheck)
	constellation.AddEndpoint(api.OneWordRound)
	constellation.AddEndpoint(api.OneWordCheck)
	constellation.AddEndpoint(api.CapOrScriptureRound)
	constellation.AddEndpoint(api.CapOrScriptureCheck)
	constellation.AddEndpoint(api.WhoSaidRound)
	constellation.AddEndpoint(api.WhoSaidCheck)
	constellation.AddEndpoint(api.CrosswordRound)
	constellation.AddEndpoint(api.CrosswordCheck)
	constellation.AddEndpoint(api.WordHuntRound)
	constellation.AddEndpoint(api.WordHuntCheck)
	constellation.AddEndpoint(api.AuthRegister)
	constellation.AddEndpoint(api.AuthLogin)
	constellation.AddEndpoint(api.AuthLogout)
	constellation.AddEndpoint(api.AuthMe)
	constellation.AddEndpoint(api.ChangePassword)
	constellation.AddEndpoint(api.AccountScores)
	constellation.AddEndpoint(api.AdminAddQuiz)
	constellation.AddEndpoint(api.AdminUpdateQuiz)
	constellation.AddEndpoint(api.AdminListQuiz)
	constellation.AddEndpoint(api.AdminAddOneWord)
	constellation.AddEndpoint(api.AdminUpdateOneWord)
	constellation.AddEndpoint(api.AdminListOneWord)
	constellation.AddEndpoint(api.AdminAddPassage)
	constellation.AddEndpoint(api.AdminUpdatePassage)
	constellation.AddEndpoint(api.AdminListPassage)
	constellation.AddEndpoint(api.AdminAddCapOrScripture)
	constellation.AddEndpoint(api.AdminUpdateCapOrScripture)
	constellation.AddEndpoint(api.AdminListCapOrScripture)
	constellation.AddEndpoint(api.AdminAddWhoSaid)
	constellation.AddEndpoint(api.AdminUpdateWhoSaid)
	constellation.AddEndpoint(api.AdminListWhoSaid)
	constellation.AddEndpoint(api.AdminAddCrossword)
	constellation.AddEndpoint(api.AdminUpdateCrossword)
	constellation.AddEndpoint(api.AdminListCrossword)
	constellation.AddEndpoint(api.AdminAddWordHunt)
	constellation.AddEndpoint(api.AdminUpdateWordHunt)
	constellation.AddEndpoint(api.AdminListWordHunt)
	constellation.AddEndpoint(api.AdminListUsers)
	constellation.AddEndpoint(api.AdminSetUserRole)
	constellation.AddEndpoint(web.Admin)

	css, err := StaticFS.ReadFile("static/styles.css")
	if err != nil {
		panic(err)
	}

	favicon, err := StaticFS.ReadFile("static/favicon.svg")
	if err != nil {
		panic(err)
	}

	constellation.StartServer(css, favicon)
}

// loadEnvFile reads KEY=VALUE pairs from path into the environment without
// overriding variables that are already set. A missing file is fine; the
// environment alone can carry PGS_URL.
func loadEnvFile(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}

	for line := range strings.SplitSeq(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")

		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		value = strings.TrimSpace(value)
		if len(value) >= 2 && (value[0] == '"' && value[len(value)-1] == '"' || value[0] == '\'' && value[len(value)-1] == '\'') {
			value = value[1 : len(value)-1]
		}
		if _, exists := os.LookupEnv(key); !exists {
			os.Setenv(key, value)
		}
	}
}
