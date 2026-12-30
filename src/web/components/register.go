package web_components

import (
	constellation "github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
)

const registerScript = `(function () {
  var form = document.getElementById('register-form');
  var username = document.getElementById('register-username');
  var password = document.getElementById('register-password');
  var confirmField = document.getElementById('register-confirm');
  var submit = document.getElementById('register-submit');
  var feedback = document.getElementById('register-feedback');
  if (!form || !username || !password || !confirmField || !submit || !feedback) return;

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
    if (password.value !== confirmField.value) {
      setFeedback('The two passwords do not match.', 'is-wrong');
      return;
    }
    submit.disabled = true;
    setFeedback('Creating your account...');
    fetch('/api/auth/register', {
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
        setFeedback(result.data.message || 'The account was not created.', 'is-wrong');
        return;
      }
      setFeedback('Account created. Welcome to the quest!', 'is-correct');
      window.location.href = '/account';
    }).catch(function () {
      submit.disabled = false;
      setFeedback('The server is unreachable right now.', 'is-wrong');
    });
  });
})();`

func Register() string {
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
								elements.H1(constellation.WebComponent{Class: "section-title", Text: "Join the quest."}),
								elements.P(constellation.WebComponent{
									Class: "section-lead",
									Text:  "Pick a username and a password of at least eight characters. New accounts join as players.",
								}),
							},
						}),
						elements.Form(constellation.WebComponent{
							Class:      "auth-panel auth-form",
							Attributes: map[string]string{"id": "register-form"},
							Children: []any{
								authField("register-username", "Username", map[string]string{
									"type":         "text",
									"name":         "username",
									"autocomplete": "username",
									"required":     "required",
									"minlength":    "3",
									"maxlength":    "32",
								}),
								authField("register-password", "Password", map[string]string{
									"type":         "password",
									"name":         "password",
									"autocomplete": "new-password",
									"required":     "required",
									"minlength":    "8",
								}),
								authField("register-confirm", "Confirm password", map[string]string{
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
											Attributes: map[string]string{"id": "register-submit", "type": "submit"},
											Text:       "Create account",
										}),
									},
								}),
								authFeedback("register-feedback"),
							},
						}),
						elements.P(constellation.WebComponent{
							Class: "auth-note",
							Children: []any{
								"Already traveling with us? ",
								elements.A(constellation.WebComponent{
									Class:      "auth-note-link",
									Attributes: map[string]string{"href": "/login"},
									Text:       "Sign in instead",
								}),
								".",
							},
						}),
					},
				}),
			},
		}),
		elements.Script(constellation.WebComponent{Children: []any{registerScript}}),
		Footer(),
	})
}
