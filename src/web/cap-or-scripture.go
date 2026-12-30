package web

import (
	web_components "bible-quest/src/web/components"
	constellation "github.com/RyannKim327/constellation"
)

var CapOrScripture = constellation.Endpoint{
	Path:  "/cap-or-scripture",
	Title: "Cap or Scripture · Bible Quest",
	Handler: constellation.HandlerSetup{
		Web: capOrScripturePage,
	},
}

func capOrScripturePage(_ *constellation.Request) string {
	return web_components.CapOrScripture()
}
