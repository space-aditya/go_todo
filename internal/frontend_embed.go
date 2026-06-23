package internal

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed all:frontend/dist
var staticFiles embed.FS

// FrontendHandler returns an HTTP handler that serves the built React app.
func FrontendHandler() http.Handler {
	sub, err := fs.Sub(staticFiles, "frontend/dist")
	if err != nil {
		panic("failed to embed frontend/dist: " + err.Error())
	}
	return http.FileServer(http.FS(sub))
}
