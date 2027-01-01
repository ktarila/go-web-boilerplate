// Package server assembles the web server: the route table, the gate each
// route declares, Swagger, and the React app.
package server

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/reqctx"
	"github.com/ktarila/go-web-boilerplate/internal/server/api"
	"github.com/ktarila/go-web-boilerplate/internal/server/apidoc"
	"github.com/ktarila/go-web-boilerplate/internal/server/core"
	"github.com/ktarila/go-web-boilerplate/internal/server/middleware"
	"github.com/ktarila/go-web-boilerplate/internal/server/route"
	"github.com/ktarila/go-web-boilerplate/internal/tracing"
	"github.com/ktarila/go-web-boilerplate/internal/web"
)

// OpenAPI is the API's description. It needs no running services.
func OpenAPI() ([]byte, error) {
	return openAPI(api.Routes(core.Base{}))
}

func openAPI(t route.Table) ([]byte, error) {
	return apidoc.Build(t, apidoc.Info{Title: "Boilerplate API", Version: "1"}, core.Problem{})
}

// New builds the handler. An invalid route table is an error, so the app does
// not start with one.
func New(base core.Base) (http.Handler, error) {
	return build(base, api.Routes(base))
}

func build(base core.Base, table route.Table) (http.Handler, error) {
	if err := table.Validate(); err != nil {
		return nil, err
	}
	spec, err := openAPI(table)
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		if err := base.App.DB.Ping(ctx); err != nil {
			base.Logger.ErrorContext(ctx, "health check", "error", err)
			http.Error(w, "database unreachable", http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte("ok"))
	})
	// The API's description and Swagger UI are for whoever is building the app:
	// the live system does not hand out a map of itself.
	if base.App != nil && !base.App.Config.IsProd() {
		mux.HandleFunc("GET /api/openapi.json", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(spec)
		})
		mux.Handle("GET /api/docs", http.RedirectHandler("/api/docs/", http.StatusMovedPermanently))
		mux.Handle("GET /api/docs/", swaggerUI())
	}
	for _, e := range table {
		e.Handler = tracing.Handler(e.Handler)
		mux.Handle(e.Key(), middleware.Trace(e)(authenticate(base, gate(e))))
	}
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		core.WriteProblem(w, http.StatusNotFound, "There is nothing at this address.")
	})
	// Everything else is the React app.
	mux.Handle("/", web.Handler())

	measure := func(next http.Handler) http.Handler { return next }
	if base.App != nil && base.App.Metrics != nil {
		measure = middleware.Measure(base.App.Metrics.Request)
	}
	return middleware.Chain(
		mux,
		middleware.RequestID(),
		toolbar(base),
		// The audit log keeps the address each change came from.
		placed,
		middleware.RequestLog(base.Logger),
		// From here to the router, pass on the request itself: see Measure.
		measure,
		middleware.Recover(base.Logger),
		middleware.SecureHeaders(),
		sameOrigin,
	), nil
}

// sameOrigin refuses a change that a browser says another site's page asked
// for. A SameSite cookie does not stop such a page signing a visitor in to
// somebody else's account. Callers that are not browsers are let through.
func sameOrigin(next http.Handler) http.Handler {
	p := http.NewCrossOriginProtection()
	p.SetDenyHandler(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			core.WriteProblem(w, http.StatusForbidden, "That request came from another site.")
		}),
	)
	return p.Handler(next)
}

// authenticate finds out who is calling, if they say.
func authenticate(base core.Base, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			next.ServeHTTP(w, r)
			return
		}
		actor, expires, err := base.App.Users.Authenticate(r.Context(), token)
		if errors.Is(err, domain.ErrUnauthenticated) {
			next.ServeHTTP(w, r) // as nobody; the gate decides
			return
		}
		if err != nil {
			base.Fail(w, r, err)
			return
		}
		ctx := reqctx.WithExpiry(reqctx.WithActor(r.Context(), actor), expires)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// gate enforces what a route declares, so no handler has to remember to.
func gate(e route.Endpoint) http.Handler {
	needs := needs(e)
	if e.Auth == route.AuthPublic {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			noteAccess(r.Context(), needs, true)
			e.Handler(w, r)
		})
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		actor, ok := reqctx.Actor(r.Context())
		noteAccess(r.Context(), needs, ok && e.Allows(actor))
		switch {
		case !ok:
			core.WriteProblem(w, http.StatusUnauthorized, "Please sign in.")
		case !e.Allows(actor):
			core.WriteProblem(w, http.StatusForbidden, "You are not allowed to do that.")
		default:
			e.Handler(w, r)
		}
	})
}

// placed puts the caller's address on the request.
func placed(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(reqctx.WithPlace(r.Context(), core.Place(r))))
	})
}
