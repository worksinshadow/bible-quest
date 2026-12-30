package web

import (
	web_components "bible-quest/src/web/components"

	constellation "github.com/RyannKim327/constellation"
)

var Account = constellation.Endpoint{
	Path:  "/account",
	Title: "Your account · Bible Quest",
	Handler: constellation.HandlerSetup{
		Web: accountPage,
	},
}

func accountPage(_ *constellation.Request) string {
	return web_components.Account()
}
