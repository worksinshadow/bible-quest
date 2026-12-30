package api

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"bible-quest/src/auth"
	"bible-quest/src/store"

	constellation "github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/middleware"
)

// AuthRegister creates an account with a username and password, gives it the
// default user role, and signs it in. POST body:
// {"username": "...", "password": "..."}.
var AuthRegister = constellation.Endpoint{
	Path:   "/api/auth/register",
	Method: constellation.POST,
	Handler: constellation.HandlerSetup{
		Api: authRegisterHandler,
	},
}

// AuthLogin signs a user in with a username and password and sets the session
// cookie. POST body: {"username": "...", "password": "..."}.
var AuthLogin = constellation.Endpoint{
	Path:   "/api/auth/login",
	Method: constellation.POST,
	Handler: constellation.HandlerSetup{
		Api: authLoginHandler,
	},
}

// AuthLogout clears the session cookie.
var AuthLogout = constellation.Endpoint{
	Path:   "/api/auth/logout",
	Method: constellation.POST,
	Handler: constellation.HandlerSetup{
		Api: authLogoutHandler,
	},
}

// AuthMe reports the signed-in account.
var AuthMe = constellation.Endpoint{
	Path:   "/api/auth/me",
	Method: constellation.GET,
	Handler: constellation.HandlerSetup{
		Api: authMeHandler,
	},
}

// ChangePassword replaces the signed-in user's password. The current password
// must be provided and verified first. POST body:
// {"current_password": "...", "new_password": "..."}.
var ChangePassword = constellation.Endpoint{
	Path:   "/api/account/change-password",
	Method: constellation.POST,
	Handler: constellation.HandlerSetup{
		Api: changePasswordHandler,
	},
}

type loginPayload struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func authLoginHandler(r *constellation.Request, w constellation.Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	s, err := currentStore()
	if err != nil {
		sendDatabaseError(w, "Accounts are unreachable right now. Try again soon.")
		return
	}

	var payload loginPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		middleware.SendApi(w, map[string]any{
			"message": "That sign-in could not be read. Try again.",
		})
		return
	}

	payload.Username = normalizeUsername(payload.Username)
	if payload.Username == "" || payload.Password == "" {
		w.WriteHeader(http.StatusBadRequest)
		middleware.SendApi(w, map[string]any{
			"message": "Enter your username and password.",
		})
		return
	}

	user, err := s.UserByUsername(payload.Username)
	if err != nil {
		sendDatabaseError(w, "Accounts are unreachable right now. Try again soon.")
		return
	}

	// Verify against the stored digest; unknown usernames get the same generic
	// reply so the endpoint cannot be used to list accounts.
	if user == nil || !auth.VerifyPassword(payload.Password, user.PasswordHash) {
		w.WriteHeader(http.StatusUnauthorized)
		middleware.SendApi(w, map[string]any{
			"message": "Invalid username or password.",
		})
		return
	}

	secret, err := auth.SessionSecret(s)
	if err != nil {
		sendDatabaseError(w, "Accounts are unreachable right now. Try again soon.")
		return
	}

	http.SetCookie(w, auth.IssueCookie(secret, user.Username, user.TokenVersion))
	middleware.SendApi(w, map[string]any{
		"ok":       true,
		"username": user.Username,
		"role":     user.Role,
	})
}

// usernamePattern allows 3-32 letters, numbers, dots, dashes, and underscores.
var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9_.-]{3,32}$`)

type registerPayload struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func authRegisterHandler(r *constellation.Request, w constellation.Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	s, err := currentStore()
	if err != nil {
		sendDatabaseError(w, "Accounts are unreachable right now. Try again soon.")
		return
	}

	var payload registerPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		middleware.SendApi(w, map[string]any{
			"message": "That sign-up could not be read. Try again.",
		})
		return
	}

	username := normalizeUsername(payload.Username)
	if !usernamePattern.MatchString(username) {
		w.WriteHeader(http.StatusBadRequest)
		middleware.SendApi(w, map[string]any{
			"message": "Usernames use 3-32 letters, numbers, dots, dashes, or underscores.",
		})
		return
	}
	if utf8.RuneCountInString(payload.Password) < auth.MinPasswordLength {
		w.WriteHeader(http.StatusBadRequest)
		middleware.SendApi(w, map[string]any{
			"message": "The password must be at least 8 characters long.",
		})
		return
	}

	hash, err := auth.HashPassword(payload.Password)
	if err != nil {
		sendDatabaseError(w, "The account could not be created. Try again soon.")
		return
	}

	// New accounts always get the default user role; only seeded or promoted
	// accounts ever become admins.
	added, err := s.AddUser(username, hash, store.RoleUser)
	if err != nil {
		sendDatabaseError(w, "The account could not be created. Try again soon.")
		return
	}
	if !added {
		w.WriteHeader(http.StatusConflict)
		middleware.SendApi(w, map[string]any{
			"message": "That username is already taken.",
		})
		return
	}

	secret, err := auth.SessionSecret(s)
	if err != nil {
		sendDatabaseError(w, "Accounts are unreachable right now. Try again soon.")
		return
	}

	// Sign the new account in right away; fresh accounts start at token
	// version 1.
	http.SetCookie(w, auth.IssueCookie(secret, username, 1))
	middleware.SendApi(w, map[string]any{
		"ok":       true,
		"username": username,
		"role":     store.RoleUser,
	})
}

func authLogoutHandler(_ *constellation.Request, w constellation.Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	http.SetCookie(w, auth.ClearCookie())
	middleware.SendApi(w, map[string]any{
		"ok":      true,
		"message": "Signed out.",
	})
}

func authMeHandler(r *constellation.Request, w constellation.Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	s, err := currentStore()
	if err != nil {
		sendDatabaseError(w, "Accounts are unreachable right now. Try again soon.")
		return
	}

	user, _, err := auth.Authenticate(asHTTPRequest(r), s)
	if err != nil {
		sendDatabaseError(w, "Accounts are unreachable right now. Try again soon.")
		return
	}
	if user == nil {
		w.WriteHeader(http.StatusUnauthorized)
		middleware.SendApi(w, map[string]any{
			"message": "Sign in to see your account.",
		})
		return
	}

	middleware.SendApi(w, map[string]any{
		"username": user.Username,
		"role":     user.Role,
	})
}

type changePasswordPayload struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func changePasswordHandler(r *constellation.Request, w constellation.Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	s, err := currentStore()
	if err != nil {
		sendDatabaseError(w, "Accounts are unreachable right now. Try again soon.")
		return
	}

	user, _, err := auth.Authenticate(asHTTPRequest(r), s)
	if err != nil {
		sendDatabaseError(w, "Accounts are unreachable right now. Try again soon.")
		return
	}
	if user == nil {
		w.WriteHeader(http.StatusUnauthorized)
		middleware.SendApi(w, map[string]any{
			"message": "Sign in before changing your password.",
		})
		return
	}

	var payload changePasswordPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		middleware.SendApi(w, map[string]any{
			"message": "That request could not be read. Try again.",
		})
		return
	}

	if !auth.VerifyPassword(payload.CurrentPassword, user.PasswordHash) {
		w.WriteHeader(http.StatusForbidden)
		middleware.SendApi(w, map[string]any{
			"message": "Your current password is incorrect.",
		})
		return
	}

	if utf8.RuneCountInString(payload.NewPassword) < auth.MinPasswordLength {
		w.WriteHeader(http.StatusBadRequest)
		middleware.SendApi(w, map[string]any{
			"message": "The new password must be at least 8 characters long.",
		})
		return
	}

	hash, err := auth.HashPassword(payload.NewPassword)
	if err != nil {
		sendDatabaseError(w, "The password could not be stored. Try again soon.")
		return
	}

	tokenVersion, err := s.UpdateUserPassword(user.Username, hash)
	if err != nil {
		sendDatabaseError(w, "The password could not be stored. Try again soon.")
		return
	}

	secret, err := auth.SessionSecret(s)
	if err != nil {
		sendDatabaseError(w, "Accounts are unreachable right now. Try again soon.")
		return
	}

	// Re-issue the cookie with the new token version so this session survives
	// the change while every other signed-in session is retired.
	http.SetCookie(w, auth.IssueCookie(secret, user.Username, tokenVersion))
	middleware.SendApi(w, map[string]any{
		"ok":      true,
		"message": "Password changed.",
	})
}

// normalizeUsername trims a submitted username. Usernames are stored exactly
// as created by the seed migrations, so they are matched case-sensitively.
func normalizeUsername(value string) string {
	return strings.TrimSpace(value)
}
