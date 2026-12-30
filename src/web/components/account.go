package web_components

import (
	constellation "github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
)

const accountScript = `(function () {
  var signedOut = document.getElementById('account-signed-out');
  var signedIn = document.getElementById('account-signed-in');
  var username = document.getElementById('account-username');
  var role = document.getElementById('account-role');
  var signOut = document.getElementById('account-sign-out');
  var form = document.getElementById('account-password-form');
  var current = document.getElementById('account-current-password');
  var next = document.getElementById('account-new-password');
  var confirmField = document.getElementById('account-confirm-password');
  var feedback = document.getElementById('account-feedback');
  if (!signedOut || !signedIn || !username || !role || !signOut || !form || !current || !next || !confirmField || !feedback) return;

  function setFeedback(message, state) {
    feedback.textContent = message;
    feedback.className = 'feedback' + (state ? ' ' + state : '');
  }

  function showSignedIn(user) {
    username.textContent = user.username || '';
    role.textContent = user.role === 'admin' ? 'Admin' : 'Player';
    signedOut.hidden = true;
    signedIn.hidden = false;
  }

  fetch('/api/auth/me', { cache: 'no-store' }).then(function (response) {
    if (!response.ok) throw new Error('signed out');
    return response.json();
  }).then(showSignedIn).catch(function () {
    signedIn.hidden = true;
    signedOut.hidden = false;
  });

  form.addEventListener('submit', function (event) {
    event.preventDefault();
    if (next.value !== confirmField.value) {
      setFeedback('The new passwords do not match.', 'is-wrong');
      return;
    }
    setFeedback('Changing your password...');
    fetch('/api/account/change-password', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ current_password: current.value, new_password: next.value })
    }).then(function (response) {
      return response.json().then(function (data) {
        return { ok: response.ok, data: data };
      });
    }).then(function (result) {
      if (!result.ok) {
        setFeedback(result.data.message || 'The password was not changed.', 'is-wrong');
        return;
      }
      setFeedback('Password changed. Other sessions were signed out.', 'is-correct');
      form.reset();
    }).catch(function () {
      setFeedback('The server is unreachable right now.', 'is-wrong');
    });
  });

  signOut.addEventListener('click', function () {
    fetch('/api/auth/logout', { method: 'POST' }).then(function () {
      window.location.href = '/';
    }).catch(function () {
      window.location.href = '/';
    });
  });
})();`

func Account() string {
	return Parent([]any{
		Header(),
		elements.Section(constellation.WebComponent{
			Class: "game-page",
			Children: []any{
				elements.Div(constellation.WebComponent{
					Class: "game-wrap",
					Children: []any{
						elements.A(constellation.WebComponent{
							Class:      "back-link",
							Attributes: map[string]string{"href": "/"},
							Text:       "Back to quests",
						}),
						elements.Div(constellation.WebComponent{
							Class: "section-heading",
							Children: []any{
								elements.Span(constellation.WebComponent{Class: "eyebrow", Text: "ACCOUNT"}),
								elements.H1(constellation.WebComponent{Class: "section-title", Text: "Your account."}),
								elements.P(constellation.WebComponent{
									Class: "section-lead",
									Text:  "See who is signed in, change your password, or sign out.",
								}),
							},
						}),
						elements.Div(constellation.WebComponent{
							Class:      "auth-panel",
							Attributes: map[string]string{"id": "account-signed-out"},
							Children: []any{
								elements.H2(constellation.WebComponent{Class: "auth-heading", Text: "Not signed in"}),
								elements.P(constellation.WebComponent{
									Class: "section-lead",
									Children: []any{
										"Sign in to manage your account, or ",
										elements.A(constellation.WebComponent{
											Class:      "auth-note-link",
											Attributes: map[string]string{"href": "/register"},
											Text:       "create a new one",
										}),
										".",
									},
								}),
								elements.Div(constellation.WebComponent{
									Class: "auth-actions",
									Children: []any{
										elements.A(constellation.WebComponent{
											Class:      "pixel-button pixel-button-primary",
											Attributes: map[string]string{"href": "/login"},
											Text:       "Sign in",
										}),
									},
								}),
							},
						}),
						elements.Div(constellation.WebComponent{
							Class:      "auth-panel",
							Attributes: map[string]string{"id": "account-signed-in", "hidden": "hidden"},
							Children: []any{
								elements.Div(constellation.WebComponent{
									Class: "auth-user",
									Children: []any{
										elements.Span(constellation.WebComponent{
											Class:      "auth-username",
											Attributes: map[string]string{"id": "account-username"},
											Text:       "",
										}),
										elements.Span(constellation.WebComponent{
											Class:      "auth-role",
											Attributes: map[string]string{"id": "account-role"},
											Text:       "",
										}),
									},
								}),
								elements.H2(constellation.WebComponent{Class: "auth-heading", Text: "Change password"}),
								elements.Form(constellation.WebComponent{
									Class:      "auth-form",
									Attributes: map[string]string{"id": "account-password-form"},
									Children: []any{
										authField("account-current-password", "Current password", map[string]string{
											"type":         "password",
											"name":         "current-password",
											"autocomplete": "current-password",
											"required":     "required",
										}),
										authField("account-new-password", "New password", map[string]string{
											"type":         "password",
											"name":         "new-password",
											"autocomplete": "new-password",
											"required":     "required",
											"minlength":    "8",
										}),
										authField("account-confirm-password", "Confirm new password", map[string]string{
											"type":         "password",
											"name":         "confirm-password",
											"autocomplete": "new-password",
											"required":     "required",
											"minlength":    "8",
										}),
										elements.Div(constellation.WebComponent{
											Class: "auth-actions",
											Children: []any{
												elements.Button(constellation.WebComponent{
													Class:      "pixel-button pixel-button-primary",
													Attributes: map[string]string{"type": "submit"},
													Text:       "Change password",
												}),
											},
										}),
									},
								}),
								authFeedback("account-feedback"),
								elements.Hr(constellation.WebComponent{Class: "auth-divider"}),
								elements.Div(constellation.WebComponent{
									Class: "auth-actions",
									Children: []any{
										elements.Button(constellation.WebComponent{
											Class:      "pixel-button",
											Attributes: map[string]string{"id": "account-sign-out", "type": "button"},
											Text:       "Sign out",
										}),
									},
								}),
							},
						}),
					},
				}),
			},
		}),
		elements.Script(constellation.WebComponent{Children: []any{accountScript}}),
		Footer(),
	})
}
