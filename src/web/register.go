package web

import (
	web_components "bible-quest/src/web/components"

	constellation "github.com/RyannKim327/constellation"
)

var Register = constellation.Endpoint{
	Path:  "/register",
	Title: "Create an account · Bible Quest",
	Handler: constellation.HandlerSetup{
		Web: registerPage,
	},
}

func registerPage(_ *constellation.Request) string {
	return web_components.Register()
}
