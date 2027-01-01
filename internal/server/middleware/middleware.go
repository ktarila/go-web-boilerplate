// Package middleware is what every web request passes through. Business rules
// do not live here: commands and background jobs never pass through it.
package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"regexp"
	"runtime/debug"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/reqctx"
	"github.com/ktarila/go-web-boilerplate/internal/server/route"
	"github.com/ktarila/go-web-boilerplate/internal/tracing"
)

// Chain applies mw outermost first.
func Chain(h http.Handler, mw ...func(http.Handler) http.Handler) http.Handler {
	for _, wrap := range slices.Backward(mw) {
		h = wrap(h)
	}
	return h
}

// Recover turns a panic into a 500 instead of ending the process. If the
// response has already started, the status cannot be changed, so the
// connection is dropped rather than left looking complete.
func Recover(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			sw := &statusWriter{ResponseWriter: w}
			defer func() {
				v := recover()
				if v == nil {
					return
				}
				if v == http.ErrAbortHandler {
					panic(v)
				}
				logger.ErrorContext(
					r.Context(),
					"panic",
					"request_id", reqctx.RequestID(r.Context()),
					"method", r.Method,
					"path", r.URL.Path,
					"panic", v,
					"stack", string(debug.Stack()),
				)
				if sw.status != 0 {
					panic(http.ErrAbortHandler)
				}
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"title":"Something went wrong on our side.","status":500}`))
			}()
			next.ServeHTTP(sw, r)
		})
	}
}

// RequestLog logs a line per request, with how many queries it made and the time
// they took. With --verbose, each query has a line too: never its arguments, which
// may be somebody's personal details.
func RequestLog(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			sw := &statusWriter{ResponseWriter: w}
			id := reqctx.RequestID(r.Context())

			var queries, inDatabase atomic.Int64
			ctx := reqctx.WithOnQuery(r.Context(), func(name string, took time.Duration) {
				inDatabase.Add(int64(took))
				if name == "" {
					return
				}
				queries.Add(1)
				ms := float64(took.Microseconds()) / 1000
				at := []any{"request_id", id, "name", name, "ms", ms}
				logger.Debug("query", at...) // Without the context: a trace has its queries already.
			})

			defer func() {
				status := sw.status
				if status == 0 {
					status = http.StatusOK
				}
				logger.InfoContext(
					r.Context(),
					"request",
					"request_id", id,
					"method", r.Method,
					"path", r.URL.Path,
					"status", status,
					"ms", time.Since(start).Milliseconds(),
					"queries", queries.Load(),
					"db_ms", time.Duration(inDatabase.Load()).Milliseconds(),
				)
			}()
			next.ServeHTTP(sw, r.WithContext(ctx))
		})
	}
}

// methods are the ones worth telling apart. A caller may send any word at all.
var methods = []string{"GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}

// OnRequest hears of a request that has ended. route is the pattern that matched
// it, such as /api/v1/admin/users/{id}, or "none".
type OnRequest func(route, method string, status int, took time.Duration)

// Measure tells fn of each request, except a stream: how long one stays open says
// nothing about how fast the app is. The router notes the pattern on the request it
// is given, so the middleware between here and there must pass on the same one,
// not a copy made by WithContext.
func Measure(fn OnRequest) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			sw := &statusWriter{ResponseWriter: w}

			// Deferred, as Recover lets some panics through.
			defer func() {
				if strings.HasPrefix(w.Header().Get("Content-Type"), "text/event-stream") {
					return
				}
				route := r.Pattern
				if _, path, ok := strings.Cut(route, " "); ok {
					route = path
				}
				if route == "" {
					route = "none"
				}
				method := r.Method
				if !slices.Contains(methods, method) {
					method = "_OTHER" // as OpenTelemetry calls it
				}
				status := sw.status
				if status == 0 {
					status = http.StatusOK
				}
				fn(route, method, status, time.Since(start))
			}()
			next.ServeHTTP(sw, r)
		})
	}
}

// Trace records the steps of each request to a route, except a stream: its trace would end
// only when the page is closed.
func Trace(e route.Endpoint) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if slices.Contains(e.Doc.Produces, "text/event-stream") {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, done := tracing.Request(
				r.Context(),
				e.Method,
				e.Path,
				reqctx.RequestID(r.Context()),
			)
			sw := &statusWriter{ResponseWriter: w}
			status := http.StatusInternalServerError // if it panics
			defer func() { done(status) }()
			next.ServeHTTP(sw, r.WithContext(ctx))
			if status = sw.status; status == 0 {
				status = http.StatusOK
			}
		})
	}
}

// statusWriter notes the status sent; zero means nothing has been sent.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (s *statusWriter) WriteHeader(code int) {
	if s.status == 0 {
		s.status = code
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusWriter) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	return s.ResponseWriter.Write(b)
}

// Unwrap lets a streaming handler flush through this writer.
func (s *statusWriter) Unwrap() http.ResponseWriter { return s.ResponseWriter }

// RequestIDHeader carries a request's id.
const RequestIDHeader = "X-Request-Id"

// A caller's id is kept only if it is safe in a log line.
var usableID = regexp.MustCompile(`^[A-Za-z0-9._-]{8,64}$`)

// RequestID gives each request an id, sent back in a header and logged, so a
// screenshot of an error leads to the exact log line.
func RequestID() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := r.Header.Get(RequestIDHeader)
			if !usableID.MatchString(id) {
				var b [6]byte
				_, _ = rand.Read(b[:])
				h := hex.EncodeToString(b[:])
				id = h[:4] + "-" + h[4:8] + "-" + h[8:]
			}
			w.Header().Set(RequestIDHeader, id)
			next.ServeHTTP(w, r.WithContext(reqctx.WithRequestID(r.Context(), id)))
		})
	}
}

// contentPolicy lets the pages load nothing from anywhere else. Inline styles
// are allowed because the editor and Swagger UI set them; inline scripts are not.
const contentPolicy = "default-src 'self'; img-src 'self' data: blob:; font-src 'self' data:; " +
	"style-src 'self' 'unsafe-inline'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'"

// SecureHeaders sets the headers that limit what a page can be made to do, and
// keeps everything but the public pages out of search engines.
func SecureHeaders() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			h.Set("Content-Security-Policy", contentPolicy)
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("X-Frame-Options", "DENY")
			h.Set("Referrer-Policy", "same-origin")
			for _, private := range []string{"/app", "/admin", "/api"} {
				if r.URL.Path == private || strings.HasPrefix(r.URL.Path, private+"/") {
					h.Set("X-Robots-Tag", "noindex, nofollow")
				}
			}
			if strings.HasPrefix(r.URL.Path, "/api/") {
				h.Set("Cache-Control", "no-store")
			}
			next.ServeHTTP(w, r)
		})
	}
}
