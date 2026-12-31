package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"bible-quest/src/store"
)

const (
	// CookieName is the session cookie set at sign-in.
	CookieName = "bq_session"

	// sessionTTL is how long a session stays valid without re-signing in.
	sessionTTL = 7 * 24 * time.Hour

	// sessionSecretKey is the app_settings row that holds the cookie signing key.
	sessionSecretKey = "session_secret"

	// sessionSecretLen is the signing key length in bytes.
	sessionSecretLen = 32
)

// Claims is the signed content of a session cookie.
type Claims struct {
	Username     string    `json:"u"`
	TokenVersion int       `json:"v"`
	ExpiresAt    time.Time `json:"e"`
}

type cookiePayload struct {
	Username     string `json:"u"`
	TokenVersion int    `json:"v"`
	ExpiresAt    int64  `json:"e"`
}

var secretCache = struct {
	sync.Mutex
	secret []byte
	loaded bool
}{}

// SessionSecret returns the cookie signing key, creating and storing it on
// first use so sessions survive restarts.
func SessionSecret(s *store.Store) ([]byte, error) {
	secretCache.Lock()
	defer secretCache.Unlock()

	if secretCache.loaded {
		return secretCache.secret, nil
	}

	value, ok, err := s.SettingValue(sessionSecretKey)
	if err != nil {
		return nil, err
	}
	if !ok {
		raw := make([]byte, sessionSecretLen)
		if _, err := rand.Read(raw); err != nil {
			return nil, err
		}
		value = base64.RawURLEncoding.EncodeToString(raw)
		if err := s.EnsureSetting(sessionSecretKey, value); err != nil {
			return nil, err
		}
	}

	secret := []byte(value)
	if len(secret) == 0 {
		return nil, errEmptySecret
	}
	secretCache.secret = secret
	secretCache.loaded = true
	return secret, nil
}

type authError string

func (e authError) Error() string { return string(e) }

const errEmptySecret = authError("session secret is empty")

// IssueCookie builds the session cookie for a signed-in user.
func IssueCookie(secret []byte, username string, tokenVersion int) *http.Cookie {
	expires := time.Now().UTC().Add(sessionTTL)

	payload, _ := json.Marshal(cookiePayload{
		Username:     username,
		TokenVersion: tokenVersion,
		ExpiresAt:    expires.Unix(),
	})
	encoded := base64.RawURLEncoding.EncodeToString(payload)

	return &http.Cookie{
		Name:     CookieName,
		Value:    signedValue(encoded, secret),
		Path:     "/",
		Expires:  expires,
		MaxAge:   int(sessionTTL.Seconds()),
		HttpOnly: true,
		Secure:   os.Getenv("SESSION_SECURE") == "1",
		SameSite: http.SameSiteLaxMode,
	}
}

// ClearCookie builds the cookie that signs a user out.
func ClearCookie() *http.Cookie {
	return &http.Cookie{
		Name:     CookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   os.Getenv("SESSION_SECURE") == "1",
		SameSite: http.SameSiteLaxMode,
	}
}

func signedValue(encoded string, secret []byte) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(encoded))
	return encoded + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// readClaims verifies the cookie signature and expiry and returns its claims.
func readClaims(value string, secret []byte) (*Claims, bool) {
	encoded, signature, found := strings.Cut(value, ".")
	if !found || encoded == "" || signature == "" {
		return nil, false
	}

	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(encoded))
	want := mac.Sum(nil)

	got, err := base64.RawURLEncoding.DecodeString(signature)
	if err != nil || !hmac.Equal(got, want) {
		return nil, false
	}

	payload, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return nil, false
	}
	var claims cookiePayload
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, false
	}
	if claims.Username == "" {
		return nil, false
	}

	expires := time.Unix(claims.ExpiresAt, 0).UTC()
	if !time.Now().Before(expires) {
		return nil, false
	}

	return &Claims{
		Username:     claims.Username,
		TokenVersion: claims.TokenVersion,
		ExpiresAt:    expires,
	}, true
}

// Authenticate reads the request's session cookie, verifies its signature,
// expiry, and token version against the stored account, and returns the user.
// It returns nil (without an error) when the request is not signed in.
func Authenticate(r *http.Request, s *store.Store) (*store.User, *Claims, error) {
	cookie, err := r.Cookie(CookieName)
	if err != nil {
		return nil, nil, nil
	}

	secret, err := SessionSecret(s)
	if err != nil {
		return nil, nil, err
	}

	claims, ok := readClaims(cookie.Value, secret)
	if !ok {
		return nil, nil, nil
	}

	user, err := s.UserByUsername(claims.Username)
	if err != nil {
		return nil, nil, err
	}
	if user == nil || user.TokenVersion != claims.TokenVersion {
		return nil, nil, nil
	}

	return user, claims, nil
}

// IsAuthenticatedRequest reports whether the request carries a valid session
// cookie for an account that still exists with the same token version. It is
// wired into the framework's Authenticated permission check.
func IsAuthenticatedRequest(r *http.Request) bool {
	s := store.Default()
	if s == nil {
		return false
	}
	user, _, err := Authenticate(r, s)
	return err == nil && user != nil
}

// IsStaffRequest reports whether the request carries a valid session for an
// account with the moderator or admin role. It is wired into the framework's
// Authorized permission check, which guards the /admin page.
func IsStaffRequest(r *http.Request) bool {
	s := store.Default()
	if s == nil {
		return false
	}
	user, _, err := Authenticate(r, s)
	return err == nil && user != nil && store.RoleAtLeast(user.Role, store.RoleModerator)
}
