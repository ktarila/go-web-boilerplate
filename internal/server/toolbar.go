package server

import (
	"net"
	"net/http"
	"strings"

	"github.com/ktarila/go-web-boilerplate/internal/reqctx"
	"github.com/ktarila/go-web-boilerplate/internal/server/core"
)

// toolbar gives the Dev toolbar in frontend/src/dev what it shows: what the newest requests and
// jobs did. Each answer also says which request it was, where the browser keeps it. There is
// none of it in production. It is outside the request log, or asking would fill that.
func toolbar(base core.Base) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if base.Traces == nil || base.App == nil || base.App.Config.IsProd() {
			return next
		}
		dev := sameOrigin(devRoutes(base))
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/api/dev/") && fromHere(r) {
				w.Header().Set("Cache-Control", "no-store")
				dev.ServeHTTP(w, r)
				return
			}
			w.Header().Set("Server-Timing", `trace;desc="`+reqctx.RequestID(r.Context())+`"`)
			exchanged(next, w, r)
		})
	}
}

func devRoutes(base core.Base) http.Handler {
	gone := func(w http.ResponseWriter) {
		core.WriteProblem(
			w,
			http.StatusNotFound,
			"The server has started again since, and no longer has it.",
		)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/dev/traces", func(w http.ResponseWriter, _ *http.Request) {
		core.WriteJSON(w, http.StatusOK, base.Traces.List())
	})
	mux.HandleFunc(
		"GET /api/dev/traces/{id}/exchange",
		func(w http.ResponseWriter, r *http.Request) {
			e, ok := base.Traces.Exchange(r.PathValue("id"))
			if !ok {
				gone(w)
				return
			}
			core.WriteJSON(w, http.StatusOK, e)
		},
	)
	mux.HandleFunc(
		"POST /api/dev/traces/{id}/steps/{step}/explain",
		func(w http.ResponseWriter, r *http.Request) {
			sql, args, ok := base.Traces.Asked(r.PathValue("id"), r.PathValue("step"))
			if !ok {
				gone(w)
				return
			}
			plan, err := base.App.DB.Explain(r.Context(), sql, args)
			if err != nil {
				// Whoever builds the app is told what Postgres said.
				core.WriteProblem(
					w,
					http.StatusConflict,
					"Postgres cannot explain it: "+err.Error(),
				)
				return
			}
			core.WriteJSON(w, http.StatusOK, plan)
		},
	)
	return mux
}

// fromHere is whether a request is from this computer, as Vite's are, and was sent to it by a
// name of its own. What the toolbar shows may hold anything, and another site's page could
// otherwise ask for it, by having its own name lead here.
func fromHere(r *http.Request) bool {
	from, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil || !net.ParseIP(from).IsLoopback() {
		return false
	}
	host := r.Host
	if name, _, err := net.SplitHostPort(host); err == nil {
		host = name
	}
	return host == "localhost" || net.ParseIP(strings.Trim(host, "[]")) != nil
}
