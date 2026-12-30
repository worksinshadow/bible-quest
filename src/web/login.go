package web

import (
	web_components "bible-quest/src/web/components"

	constellation "github.com/RyannKim327/constellation"
)

var Login = constellation.Endpoint{
	Path:  "/login",
	Title: "Sign in · Bible Quest",
	Handler: constellation.HandlerSetup{
		Web: loginPage,
	},
}

func loginPage(_ *constellation.Request) string {
	return web_components.Login()
}
