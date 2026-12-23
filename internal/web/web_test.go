package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"
)

func TestHandler(t *testing.T) {
	h := handler(fstest.MapFS{
		"index.html":      {Data: []byte("<html>app</html>")},
		"assets/app-1.js": {Data: []byte("run()")},
		".gitkeep":        {},
	})
	for _, c := range []struct {
		path string
		code int
		body string
		keep bool // cached for good
	}{
		{"/", 200, "app", false},
		{"/app/tickets/7", 200, "app", false}, // the app's own route
		{"/assets/app-1.js", 200, "run()", true},
		{"/assets/app-0.js", 404, "", false}, // an old build: HTML here would be run as script
		{"/.gitkeep", 200, "app", false},
		{"/../../etc/passwd", 200, "app", false},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, &http.Request{Method: "GET", URL: &url.URL{Path: c.path}})
		if rec.Code != c.code || !strings.Contains(rec.Body.String(), c.body) {
			t.Errorf("%s: %d %q", c.path, rec.Code, rec.Body)
		}
		if got := strings.Contains(rec.Header().Get("Cache-Control"), "immutable"); got != c.keep {
			t.Errorf("%s: cached for good = %v", c.path, got)
		}
	}
}

func TestWithoutTheAppBuiltItSaysSo(t *testing.T) {
	rec := httptest.NewRecorder()
	handler(fstest.MapFS{}).ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("%d", rec.Code)
	}
}

func TestRobotsLeaveTheAppAlone(t *testing.T) {
	rec := httptest.NewRecorder()
	Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/robots.txt", nil))
	if got := rec.Body.String(); !strings.Contains(got, "Disallow: /app\n") || strings.Contains(got, "Disallow: /\n") {
		t.Errorf("robots.txt: %q", got)
	}
}
