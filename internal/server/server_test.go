package server

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/reqctx"
	"github.com/ktarila/go-web-boilerplate/internal/server/core"
	"github.com/ktarila/go-web-boilerplate/internal/server/route"
)

func handler(t *testing.T, extra ...route.Endpoint) http.Handler {
	t.Helper()
	h, err := build(core.Base{Logger: slog.New(slog.DiscardHandler), Version: "test"}, extra)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func get(h http.Handler, method, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func endpoint(access []domain.Role, run http.HandlerFunc) route.Endpoint {
	return route.Endpoint{
		Method:  "GET",
		Path:    "/api/v1/secret",
		Auth:    route.AuthRequired,
		Access:  access,
		Handler: run,
		Doc:     route.Doc{OperationID: "secret", Summary: "A secret."},
	}
}

func TestTheCommittedAPIDescriptionIsCurrent(t *testing.T) {
	want, err := OpenAPI()
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("../../api/openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Error("api/openapi.json is out of date; run: make openapi")
	}
}

func TestAnInvalidRouteTableStopsTheApp(t *testing.T) {
	e := endpoint(nil, func(http.ResponseWriter, *http.Request) {})
	if _, err := build(core.Base{}, route.Table{e}); err == nil {
		t.Error("the app started with a route that does not say who may call it")
	}
}

func TestTheGate(t *testing.T) {
	e := endpoint([]domain.Role{domain.RoleAgent}, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	if got := get(handler(t, e), "GET", "/api/v1/secret").Code; got != http.StatusUnauthorized {
		t.Errorf("anonymous: %d", got)
	}
	for role, want := range map[domain.Role]int{
		domain.RoleAgent:  http.StatusNoContent,
		domain.RoleMember: http.StatusForbidden,
		// Being an admin is not a way round a rule; nothing is blanket.
		domain.RoleAdmin: http.StatusForbidden,
	} {
		r := httptest.NewRequest("GET", "/api/v1/secret", nil)
		r = r.WithContext(
			reqctx.WithActor(r.Context(), domain.Actor{
				Source: domain.SourceWeb,
				UserID: "x",
				Roles:  []domain.Role{role},
			}),
		)
		rec := httptest.NewRecorder()
		gate(e).ServeHTTP(rec, r)
		if rec.Code != want {
			t.Errorf("%s: %d, want %d", role, rec.Code, want)
		}
	}
}

func TestAPanicIsAPlainErrorThatSaysNothing(t *testing.T) {
	e := endpoint(nil, func(http.ResponseWriter, *http.Request) { panic("password=hunter2") })
	e.Auth = route.AuthPublic
	rec := get(handler(t, e), "GET", "/api/v1/secret")
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "hunter2") {
		t.Errorf("%d %s", rec.Code, rec.Body)
	}
}

func TestUnknownAddresses(t *testing.T) {
	h := handler(t)
	// Under /api/ it is JSON, never the web app's page.
	for _, method := range []string{"GET", "POST"} {
		rec := get(h, method, "/api/v1/nope")
		if rec.Code != http.StatusNotFound || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
			t.Errorf("%s: %d %s", method, rec.Code, rec.Header().Get("Content-Type"))
		}
	}
	if got := get(h, "POST", "/").Code; got != http.StatusMethodNotAllowed {
		t.Errorf("POST to a page: %d", got)
	}
}

func TestOnlyPublicPagesMayBeIndexed(t *testing.T) {
	h := handler(t)
	for path, private := range map[string]bool{
		"/":                 false,
		"/apple":            false,
		"/app":              true,
		"/app/design":       true,
		"/admin":            true,
		"/api/openapi.json": true,
	} {
		rec := get(h, "GET", path)
		if got := rec.Header().Get("X-Robots-Tag") != ""; got != private {
			t.Errorf("%s: kept out of search engines = %v, want %v", path, got, private)
		}
		if rec.Header().Get("Content-Security-Policy") == "" || rec.Header().Get("X-Request-Id") == "" {
			t.Errorf("%s: a header is missing", path)
		}
	}
}
