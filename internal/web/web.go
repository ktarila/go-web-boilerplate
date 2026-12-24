// Package web serves the React app out of the binary (frontend/embed.go). In a
// binary built without `make build`, the handler says the app is missing.
package web

import (
	"bytes"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/ktarila/go-web-boilerplate/frontend"
)

// Handler serves the app: a path naming a built file gets that file, any other
// gets index.html so the app's own routes survive a reload.
func Handler() http.Handler {
	dist, err := fs.Sub(frontend.Files, "dist")
	if err != nil {
		panic(err) // a literal directory of the embed above
	}
	return handler(dist)
}

// robotsTxt keeps the app itself out of search engines; the public pages are welcome there.
const robotsTxt = "User-agent: *\nDisallow: /app\nDisallow: /admin\nDisallow: /api\n"

func handler(dist fs.FS) http.Handler {
	index, err := fs.ReadFile(dist, "index.html")
	built := err == nil
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if r.URL.Path == "/robots.txt" {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			_, _ = io.WriteString(w, robotsTxt)
			return
		}
		if !built {
			http.Error(
				w,
				"The web app is not built into this binary. Run: make build",
				http.StatusServiceUnavailable,
			)
			return
		}
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name != "" && name != "index.html" && !strings.HasPrefix(path.Base(name), ".") {
			if f, err := dist.Open(name); err == nil {
				defer f.Close()
				if st, err := f.Stat(); err == nil && !st.IsDir() {
					w.Header().Set("Cache-Control", "no-cache")
					if strings.HasPrefix(name, "assets/") {
						// Named after their contents, so they never change.
						w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
					}
					http.ServeContent(w, r, name, time.Time{}, f.(io.ReadSeeker))
					return
				}
			}
			// A missing build file is a 404; answering with HTML would be run as script.
			if strings.HasPrefix(name, "assets/") {
				http.NotFound(w, r)
				return
			}
		}
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		http.ServeContent(w, r, "index.html", time.Time{}, bytes.NewReader(index))
	})
}
