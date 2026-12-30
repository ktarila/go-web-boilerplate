package middleware

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

func TestMeasure(t *testing.T) {
	type seen struct {
		route, method string
		status        int
	}
	var got []seen
	measure := Measure(func(route, method string, status int, _ time.Duration) {
		got = append(got, seen{route, method, status})
	})
	mux := http.NewServeMux()
	mux.HandleFunc("GET /things/{id}", func(http.ResponseWriter, *http.Request) {})
	mux.HandleFunc("GET /panic", func(http.ResponseWriter, *http.Request) { panic("oh no") })
	mux.HandleFunc("GET /cut", func(http.ResponseWriter, *http.Request) {
		panic(http.ErrAbortHandler)
	})
	mux.HandleFunc("GET /events", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: x\n\n"))
	})
	mux.HandleFunc("/any/", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})
	h := Chain(mux, measure, Recover(slog.New(slog.DiscardHandler)), SecureHeaders())

	for _, c := range []struct {
		method, path string
		want         []seen
	}{
		{"GET", "/things/1", []seen{{"/things/{id}", "GET", 200}}},
		{"GET", "/things/2", []seen{{"/things/{id}", "GET", 200}}},
		{"GET", "/panic", []seen{{"/panic", "GET", 500}}},
		{"GET", "/cut", []seen{{"/cut", "GET", 200}}},
		{"GET", "/events", nil},
		{"INVENTED", "/any/x", []seen{{"/any/", "_OTHER", 418}}},
		{"GET", "/nowhere", []seen{{"none", "GET", 404}}},
	} {
		got = nil
		func() {
			defer func() { _ = recover() }() // as net/http does
			r := httptest.NewRequestWithContext(t.Context(), c.method, c.path, nil)
			h.ServeHTTP(httptest.NewRecorder(), r)
		}()
		if !slices.Equal(got, c.want) {
			t.Errorf("%s %s: %+v", c.method, c.path, got)
		}
	}
}
