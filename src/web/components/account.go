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
  var totalPoints = document.getElementById('account-total-points');
  var totalSolved = document.getElementById('account-total-solved');
  var difficultyRows = document.getElementById('account-scores-difficulty');
  var gameRows = document.getElementById('account-scores-games');
  var adminLink = document.getElementById('account-admin-link');
  if (!signedOut || !signedIn || !username || !role || !signOut || !form || !current || !next || !confirmField || !feedback) return;
  if (!totalPoints || !totalSolved || !difficultyRows || !gameRows) return;

  function setFeedback(message, state) {
    feedback.textContent = message;
    feedback.className = 'feedback' + (state ? ' ' + state : '');
  }

  function scoreRow(label, solved, points) {
    var row = document.createElement('div');
    row.className = 'score-row';
    var name = document.createElement('span');
    name.className = 'score-row-label';
    name.textContent = label;
    var stats = document.createElement('span');
    stats.className = 'score-row-stats';
    stats.textContent = solved + ' solved · ' + points + ' pts';
    row.appendChild(name);
    row.appendChild(stats);
    return row;
  }

  function label(value) {
    var text = String(value || '');
    return text.charAt(0).toUpperCase() + text.slice(1);
  }

  function loadScores() {
    fetch('/api/account/scores', { cache: 'no-store' }).then(function (response) {
      if (!response.ok) throw new Error('scores unavailable');
      return response.json();
    }).then(function (data) {
      totalPoints.textContent = String(data.total_points || 0);
      totalSolved.textContent = String(data.total_solved || 0);

      difficultyRows.innerHTML = '';
      (data.by_difficulty || []).forEach(function (row) {
        difficultyRows.appendChild(scoreRow(label(row.difficulty), row.solved, row.points));
      });

      gameRows.innerHTML = '';
      (data.by_game || []).forEach(function (row) {
        gameRows.appendChild(scoreRow(row.name || label(row.game), row.solved, row.points));
      });
    }).catch(function () {
      totalPoints.textContent = '—';
      totalSolved.textContent = '—';
      difficultyRows.innerHTML = '';
      gameRows.innerHTML = '';
    });
  }

  function showSignedIn(user) {
    username.textContent = user.username || '';
    role.textContent = user.role === 'admin' ? 'Admin' : user.role === 'moderator' ? 'Moderator' : 'Player';
    if (adminLink) adminLink.hidden = user.role !== 'admin' && user.role !== 'moderator';
    signedOut.hidden = true;
    signedIn.hidden = false;
    loadScores();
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
								elements.Div(constellation.WebComponent{
									Class: "score-board",
									Children: []any{
										elements.Div(constellation.WebComponent{
											Class: "score-summary",
											Children: []any{
												elements.Div(constellation.WebComponent{
													Class: "score-card",
													Children: []any{
														elements.Span(constellation.WebComponent{
															Class:      "score-card-value",
															Attributes: map[string]string{"id": "account-total-points"},
															Text:       "—",
														}),
														elements.Span(constellation.WebComponent{Class: "score-card-label", Text: "Points"}),
													},
												}),
												elements.Div(constellation.WebComponent{
													Class: "score-card",
													Children: []any{
														elements.Span(constellation.WebComponent{
															Class:      "score-card-value",
															Attributes: map[string]string{"id": "account-total-solved"},
															Text:       "—",
														}),
														elements.Span(constellation.WebComponent{Class: "score-card-label", Text: "Solved"}),
													},
												}),
											},
										}),
										elements.H3(constellation.WebComponent{Class: "auth-heading score-heading", Text: "By difficulty"}),
										elements.Div(constellation.WebComponent{
											Attributes: map[string]string{"id": "account-scores-difficulty"},
											Children: []any{
												elements.Div(constellation.WebComponent{Class: "score-loading", Text: "Loading points..."}),
											},
										}),
										elements.H3(constellation.WebComponent{Class: "auth-heading score-heading", Text: "By game"}),
										elements.Div(constellation.WebComponent{
											Attributes: map[string]string{"id": "account-scores-games"},
											Children: []any{
												elements.Div(constellation.WebComponent{Class: "score-loading", Text: "Loading points..."}),
											},
										}),
									},
								}),
								elements.Hr(constellation.WebComponent{Class: "auth-divider"}),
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
									Class: "auth-actions admin-actions",
									Children: []any{
										elements.Button(constellation.WebComponent{
											Class:      "pixel-button",
											Attributes: map[string]string{"id": "account-sign-out", "type": "button"},
											Text:       "Sign out",
										}),
										elements.A(constellation.WebComponent{
											Class:      "pixel-button admin-link",
											Attributes: map[string]string{"href": "/admin", "id": "account-admin-link", "hidden": "hidden"},
											Text:       "Admin tools",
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
