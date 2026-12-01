package main

import (
	"embed"

	src_web "us-app/src/web"

	"github.com/RyannKim327/constellation"
)

//go:embed all:static
var StaticFS embed.FS

func main() {
	styles, err := StaticFS.ReadFile("static/styles.css")
	if err != nil {
		panic(err)
	}

	constellation.AddEndpoint(src_web.Index)
	constellation.AddEndpoint(src_web.App)

	constellation.SetErrorPages(constellation.ErrorPages{
		NotFound:  src_web.NotFound,
		Forbidden: src_web.Forbidden,
	})

	constellation.StartServer(styles, nil)
}
