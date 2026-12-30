package api

import (
	"errors"
	"math/rand/v2"
	"net/http"
	"strings"
	"sync"

	"bible-quest/src/store"

	constellation "github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/middleware"
)

// errNoStore is returned when the app started without a database.
var errNoStore = errors.New("the database is not configured")

// currentStore returns the default store or an error when no database is
// configured.
func currentStore() (*store.Store, error) {
	s := store.Default()
	if s == nil {
		return nil, errNoStore
	}
	return s, nil
}

// sendDatabaseError answers a request that cannot be served without the
// database.
func sendDatabaseError(w constellation.Response, message string) {
	w.WriteHeader(http.StatusServiceUnavailable)
	middleware.SendApi(w, map[string]any{
		"message": message,
	})
}

// identifiable is implemented by every round type so pickRound can avoid
// serving the same round back-to-back.
type identifiable interface {
	identifier() string
}

// lastRoundPick remembers the last round served per game and difficulty.
var lastRoundPick = struct {
	mu    sync.Mutex
	byKey map[string]string
}{byKey: make(map[string]string)}

// pickRound chooses a random round index, avoiding the round served last for
// the same game and difficulty. rounds must not be empty.
func pickRound[T identifiable](game string, level difficulty, rounds []T) int {
	index := rand.IntN(len(rounds))
	if len(rounds) > 1 {
		key := game + "/" + string(level)

		lastRoundPick.mu.Lock()
		last := lastRoundPick.byKey[key]
		lastRoundPick.mu.Unlock()

		if rounds[index].identifier() == last {
			index = (index + 1) % len(rounds)
		}

		lastRoundPick.mu.Lock()
		lastRoundPick.byKey[key] = rounds[index].identifier()
		lastRoundPick.mu.Unlock()
	}
	return index
}

// parseRoundKey splits a "difficulty/id" round key into its parts.
func parseRoundKey(key string) (difficulty, string, bool) {
	level, id, found := strings.Cut(key, "/")
	if !found {
		return "", "", false
	}
	parsed, ok := parseDifficulty(level)
	if !ok || id == "" {
		return "", "", false
	}
	return parsed, id, true
}

// asHTTPRequest converts a constellation request to the net/http request the
// auth package works with. The two request types share an underlying struct.
func asHTTPRequest(r *constellation.Request) *http.Request {
	return (*http.Request)(r)
}
