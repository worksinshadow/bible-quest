package test

import (
	"strings"
	"testing"

	web_components "bible-quest/src/web/components"
)

// TestAccountPagesRender checks that the login, register, and account pages
// carry the element ids and API calls their browser scripts depend on.
func TestAccountPagesRender(t *testing.T) {
	pages := map[string]string{
		"login":    web_components.Login(),
		"register": web_components.Register(),
		"account":  web_components.Account(),
	}

	checks := map[string][]string{
		"login": {
			`id="login-form"`,
			`id="login-username"`,
			`id="login-password"`,
			`id="login-submit"`,
			`id="login-feedback"`,
			"/api/auth/login",
			"/api/auth/me",
			`href="/register"`,
		},
		"register": {
			`id="register-form"`,
			`id="register-username"`,
			`id="register-password"`,
			`id="register-confirm"`,
			`id="register-submit"`,
			`id="register-feedback"`,
			"/api/auth/register",
			`href="/login"`,
		},
		"account": {
			`id="account-signed-out"`,
			`id="account-signed-in"`,
			`id="account-username"`,
			`id="account-role"`,
			`id="account-password-form"`,
			`id="account-current-password"`,
			`id="account-new-password"`,
			`id="account-confirm-password"`,
			`id="account-sign-out"`,
			`id="account-feedback"`,
			`id="account-total-points"`,
			`id="account-total-solved"`,
			`id="account-scores-difficulty"`,
			`id="account-scores-games"`,
			"/api/auth/me",
			"/api/account/scores",
			"/api/account/change-password",
			"/api/auth/logout",
			`href="/login"`,
		},
	}

	for name, page := range pages {
		for _, fragment := range checks[name] {
			if !strings.Contains(page, fragment) {
				t.Errorf("%s page is missing %q", name, fragment)
			}
		}
	}
}
