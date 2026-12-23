// Package frontend holds the built React app, so the Go binary can carry it.
// `npm run build` fills dist/; before that it holds only .gitkeep.
package frontend

import "embed"

// "all:" because .gitkeep starts with a dot.
//
//go:embed all:dist
var Files embed.FS
