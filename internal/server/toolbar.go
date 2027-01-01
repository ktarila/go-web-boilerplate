package server

import (
	"net"
	"net/http"

	"github.com/ktarila/go-web-boilerplate/internal/reqctx"
	"github.com/ktarila/go-web-boilerplate/internal/server/core"
)

// toolbar gives the Dev toolbar in frontend/src/dev what it shows: what the newest requests and
// jobs did, with their logs. Those may hold anything, so only this computer may ask. Each answer also says which request it was, where the browser keeps it. There is
// none of it in production. It is outside the request log, or asking would fill that.
func toolbar(base core.Base) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if base.Traces == nil || base.App == nil || base.App.Config.IsProd() {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet && r.URL.Path == "/api/dev/traces" && fromHere(r) {
				w.Header().Set("Cache-Control", "no-store")
				core.WriteJSON(w, http.StatusOK, base.Traces.List())
				return
			}
			w.Header().Set("Server-Timing", `trace;desc="`+reqctx.RequestID(r.Context())+`"`)
			next.ServeHTTP(w, r)
		})
	}
}

// fromHere is whether a request is from this computer, as Vite's are.
func fromHere(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	return err == nil && net.ParseIP(host).IsLoopback()
}
