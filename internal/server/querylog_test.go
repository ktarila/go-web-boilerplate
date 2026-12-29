package server

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/apptest"
	"github.com/ktarila/go-web-boilerplate/internal/server/core"
)

// requestLog asks for path, and returns the names of the queries logged and the
// request's own line.
func requestLog(
	t *testing.T,
	a *apptest.App,
	level slog.Level,
	path, token string,
) (names []string, line map[string]any) {
	t.Helper()
	var logged bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logged, &slog.HandlerOptions{Level: level}))
	h, err := New(core.Base{App: a.App, Logger: logger})
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequestWithContext(t.Context(), "GET", path, nil)
	r.Header.Set("X-Request-Id", "the-request")
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if token != "" && w.Code != http.StatusOK {
		t.Fatalf("%s: %d %s", path, w.Code, w.Body)
	}

	for l := range strings.Lines(logged.String()) {
		var v map[string]any
		if err := json.Unmarshal([]byte(l), &v); err != nil {
			t.Fatal(err)
		}
		if v["request_id"] != "the-request" {
			t.Errorf("a line without the request's id: %s", l)
		}
		switch v["msg"] {
		case "query":
			names = append(names, v["name"].(string))
		case "request":
			line = v
		}
	}
	if line == nil {
		t.Fatalf("no line for the request in %s", logged.String())
	}
	return names, line
}

func TestTheRequestLogCountsQueries(t *testing.T) {
	a, b := start(t)
	a.User("aisha@example.com")
	b.signIn("aisha@example.com")

	names, line := requestLog(t, a, slog.LevelDebug, "/api/v1/me", b.token)
	if len(names) == 0 || line["queries"] != float64(len(names)) {
		t.Errorf("counted %v queries, and logged %q", line["queries"], names)
	}
	if _, ok := line["db_ms"].(float64); !ok {
		t.Errorf("no time in the database: %v", line)
	}

	// Without --verbose they are counted, and not listed.
	quiet, line := requestLog(t, a, slog.LevelInfo, "/api/v1/me", b.token)
	if len(quiet) != 0 || line["queries"] != float64(len(names)) {
		t.Errorf("not verbose: counted %v, and logged %q", line["queries"], quiet)
	}

	if _, line := requestLog(t, a, slog.LevelDebug, "/api/nowhere", ""); line["queries"] != float64(0) {
		t.Errorf("a page that asks nothing of the database: %v", line)
	}
}
