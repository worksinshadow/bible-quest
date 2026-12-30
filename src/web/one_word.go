package web

import (
	web_components "bible-quest/src/web/components"
	constellation "github.com/RyannKim327/constellation"
)

var OneWord = constellation.Endpoint{
	Path:  "/one-word",
	Title: "One Word · Bible Quest",
	Handler: constellation.HandlerSetup{
		Web: oneWordPage,
	},
}

func oneWordPage(_ *constellation.Request) string {
	return web_components.OneWord()
}
