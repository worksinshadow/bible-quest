package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"bible-quest/src/auth"
	"bible-quest/src/store"

	constellation "github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/middleware"
)

// The endpoints below manage accounts. They are stricter than the game-data
// endpoints: only admins reach them, so moderators can edit quests but never
// hand out roles.

var AdminListUsers = constellation.Endpoint{
	Path:   "/api/admin/users",
	Method: constellation.GET,
	Handler: constellation.HandlerSetup{
		Api: adminListUsersHandler,
	},
}

var AdminSetUserRole = constellation.Endpoint{
	Path:   "/api/admin/users/role",
	Method: constellation.PUT,
	Handler: constellation.HandlerSetup{
		Api: adminSetUserRoleHandler,
	},
}

// requireAdminOnly verifies the request belongs to a signed-in admin and
// returns the account. It writes the error reply itself.
func requireAdminOnly(r *constellation.Request, w constellation.Response) (*store.User, bool) {
	s, err := currentStore()
	if err != nil {
		sendDatabaseError(w, "Accounts are unreachable right now. Try again soon.")
		return nil, false
	}

	user, _, err := auth.Authenticate(asHTTPRequest(r), s)
	if err != nil {
		sendDatabaseError(w, "Accounts are unreachable right now. Try again soon.")
		return nil, false
	}
	if user == nil {
		w.WriteHeader(http.StatusUnauthorized)
		middleware.SendApi(w, map[string]any{
			"message": "Sign in with an admin account to manage users.",
		})
		return nil, false
	}
	if !store.RoleAtLeast(user.Role, store.RoleAdmin) {
		w.WriteHeader(http.StatusForbidden)
		middleware.SendApi(w, map[string]any{
			"message": "Admin rights are required to manage users.",
		})
		return nil, false
	}
	return user, true
}

// adminUserPayload is the account shape the users list sends; password
// material never leaves the server.
type adminUserPayload struct {
	Username  string    `json:"username"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

// adminListUsersHandler serves GET /api/admin/users?search=<term>. The search
// term is optional and matches usernames case-insensitively.
func adminListUsersHandler(r *constellation.Request, w constellation.Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if _, ok := requireAdminOnly(r, w); !ok {
		return
	}

	s, err := currentStore()
	if err != nil {
		sendDatabaseError(w, "The database is not available.")
		return
	}

	users, err := s.UserList(r.URL.Query().Get("search"))
	if err != nil {
		sendDatabaseError(w, "The user list could not be loaded. Try again soon.")
		return
	}

	items := make([]adminUserPayload, 0, len(users))
	for _, user := range users {
		items = append(items, adminUserPayload{
			Username:  user.Username,
			Role:      user.Role,
			CreatedAt: user.CreatedAt,
		})
	}
	middleware.SendApi(w, map[string]any{
		"items": items,
	})
}

type adminUserRolePayload struct {
	Username string `json:"username"`
	Role     string `json:"role"`
}

// adminSetUserRoleHandler serves PUT /api/admin/users/role with
// {"username": "...", "role": "user"|"moderator"}. Admin accounts are not
// granted or removed here, and nobody can change their own role.
func adminSetUserRoleHandler(r *constellation.Request, w constellation.Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	caller, ok := requireAdminOnly(r, w)
	if !ok {
		return
	}

	s, err := currentStore()
	if err != nil {
		sendDatabaseError(w, "The database is not available.")
		return
	}

	var payload adminUserRolePayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		adminReject(w, "That role change could not be read. Send it as JSON.")
		return
	}

	username := strings.TrimSpace(payload.Username)
	role := strings.TrimSpace(payload.Role)
	if role != store.RoleUser && role != store.RoleModerator {
		adminReject(w, "The role must be \"user\" or \"moderator\"; admin accounts are managed outside this endpoint.")
		return
	}
	if username == "" {
		adminReject(w, "The role change needs a username.")
		return
	}
	if username == caller.Username {
		adminReject(w, "You cannot change your own role.")
		return
	}

	updated, err := s.SetUserRole(username, role)
	if err != nil {
		sendDatabaseError(w, "The role could not be changed. Try again soon.")
		return
	}
	if !updated {
		w.WriteHeader(http.StatusNotFound)
		middleware.SendApi(w, map[string]any{
			"message": "No account with that username.",
		})
		return
	}

	middleware.SendApi(w, map[string]any{
		"ok":       true,
		"username": username,
		"role":     role,
		"message":  "Role updated.",
	})
}
