package web_components

import (
	"maps"

	constellation "github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
)

// authField renders one labeled input for the account forms. The attributes
// map carries the input type, name, autocomplete, and anything else the field
// needs; the id is added automatically.
func authField(id, label string, attributes map[string]string) any {
	fields := maps.Clone(attributes)
	fields["id"] = id

	return elements.Div(constellation.WebComponent{
		Class: "auth-field",
		Children: []any{
			elements.Label(constellation.WebComponent{
				Class:      "auth-label",
				Attributes: map[string]string{"for": id},
				Text:       label,
			}),
			elements.Input(constellation.WebComponent{
				Class:      "auth-input",
				Attributes: fields,
			}),
		},
	})
}

// authFeedback renders the status line the account scripts write to.
func authFeedback(id string) any {
	return elements.Div(constellation.WebComponent{
		Class:      "feedback",
		Attributes: map[string]string{"id": id, "role": "status", "aria-live": "polite"},
		Text:       "",
	})
}
