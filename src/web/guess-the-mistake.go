package web

import (
	web_components "bible-quest/src/web/components"
	constellation "github.com/RyannKim327/constellation"
)

var GuessTheMistake = constellation.Endpoint{
	Path:  "/guess-the-mistake",
	Title: "Guess the Mistake · Bible Quest",
	Handler: constellation.HandlerSetup{
		Web: guessTheMistakePage,
	},
}

func guessTheMistakePage(_ *constellation.Request) string {
	return web_components.GuessTheMistake()
}
