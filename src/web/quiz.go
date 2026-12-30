package web

import (
	web_components "bible-quest/src/web/components"
	constellation "github.com/RyannKim327/constellation"
)

var Quiz = constellation.Endpoint{
	Path:  "/quiz",
	Title: "Bible Quiz · Bible Quest",
	Handler: constellation.HandlerSetup{
		Web: quizPage,
	},
}

func quizPage(_ *constellation.Request) string {
	return web_components.Quiz()
}
