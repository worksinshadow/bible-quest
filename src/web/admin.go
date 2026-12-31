package web

import (
	web_components "bible-quest/src/web/components"

	constellation "github.com/RyannKim327/constellation"
)

// Admin is the game-data tools page. It is wired to the framework's
// Authorized permission, so signed-out visitors and non-admins get the 403
// page before the page ever renders; the script double-checks the session.
var Admin = constellation.Endpoint{
	Path:       "/admin",
	Title:      "Game data · Bible Quest",
	Permission: constellation.Authorized,
	Handler: constellation.HandlerSetup{
		Web: adminPage,
	},
}

func adminPage(_ *constellation.Request) string {
	return web_components.Admin()
}
