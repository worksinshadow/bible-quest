package web_components

import (
	constellation "github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
)

const loginScript = `(function () {
  var form = document.getElementById('login-form');
  var username = document.getElementById('login-username');
  var password = document.getElementById('login-password');
  var submit = document.getElementById('login-submit');
  var feedback = document.getElementById('login-feedback');
  if (!form || !username || !password || !submit || !feedback) return;

  function setFeedback(message, state) {
    feedback.textContent = message;
    feedback.className = 'feedback' + (state ? ' ' + state : '');
  }

  // Visitors who already have a session skip the form.
  fetch('/api/auth/me', { cache: 'no-store' }).then(function (response) {
    if (response.ok) window.location.href = '/account';
  }).catch(function () {});

  form.addEventListener('submit', function (event) {
    event.preventDefault();
    submit.disabled = true;
    setFeedback('Signing in...');
    fetch('/api/auth/login', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username: username.value, password: password.value })
    }).then(function (response) {
      return response.json().then(function (data) {
        return { ok: response.ok, data: data };
      });
    }).then(function (result) {
      if (!result.ok) {
        submit.disabled = false;
        setFeedback(result.data.message || 'Signing in failed.', 'is-wrong');
        return;
      }
      setFeedback('Signed in. Taking you to your account...', 'is-correct');
      window.location.href = '/account';
    }).catch(function () {
      submit.disabled = false;
      setFeedback('The server is unreachable right now.', 'is-wrong');
    });
  });
})();`

func Login() string {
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
								elements.H1(constellation.WebComponent{Class: "section-title", Text: "Welcome back."}),
								elements.P(constellation.WebComponent{
									Class: "section-lead",
									Text:  "Sign in with your username and password to continue the journey.",
								}),
							},
						}),
						elements.Form(constellation.WebComponent{
							Class:      "auth-panel auth-form",
							Attributes: map[string]string{"id": "login-form"},
							Children: []any{
								authField("login-username", "Username", map[string]string{
									"type":         "text",
									"name":         "username",
									"autocomplete": "username",
									"required":     "required",
								}),
								authField("login-password", "Password", map[string]string{
									"type":         "password",
									"name":         "password",
									"autocomplete": "current-password",
									"required":     "required",
								}),
								elements.Div(constellation.WebComponent{
									Class: "auth-actions",
									Children: []any{
										elements.Button(constellation.WebComponent{
											Class:      "pixel-button pixel-button-primary",
											Attributes: map[string]string{"id": "login-submit", "type": "submit"},
											Text:       "Sign in",
										}),
									},
								}),
								authFeedback("login-feedback"),
							},
						}),
						elements.P(constellation.WebComponent{
							Class: "auth-note",
							Children: []any{
								"New to the quest? ",
								elements.A(constellation.WebComponent{
									Class:      "auth-note-link",
									Attributes: map[string]string{"href": "/register"},
									Text:       "Create an account",
								}),
								" and pick up where you left off.",
							},
						}),
					},
				}),
			},
		}),
		elements.Script(constellation.WebComponent{Children: []any{loginScript}}),
		Footer(),
	})
}
