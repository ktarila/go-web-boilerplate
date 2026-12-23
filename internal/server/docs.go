package server

import (
	"embed"
	"io/fs"
	"net/http"
)

// Swagger UI, from npm's swagger-ui-dist by `make swagger-ui`. index.html and
// init.js are ours, so the page has no inline script for the content policy
// to refuse.
//
//go:embed swagger
var swaggerFiles embed.FS

func swaggerUI() http.Handler {
	files, err := fs.Sub(swaggerFiles, "swagger")
	if err != nil {
		panic(err) // a literal directory of the embed above
	}
	return http.StripPrefix("/api/docs/", http.FileServerFS(files))
}
