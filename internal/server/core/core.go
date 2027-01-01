// Package core is what every handler shares: JSON in and out, and the one
// place an error becomes an HTTP response.
package core

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime/multipart"
	"net"
	"net/http"
	"strings"

	"github.com/ktarila/go-web-boilerplate/internal/app"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/reqctx"
	"github.com/ktarila/go-web-boilerplate/internal/tracing"
)

// Base is what handlers need.
type Base struct {
	App     *app.App
	Logger  *slog.Logger
	Version string
	// Traces is what the toolbar shows. It is nil in production.
	Traces *tracing.Recent
}

// Problem is an error body, shaped after RFC 9457.
type Problem struct {
	Title  string            `json:"title"`
	Status int               `json:"status"`
	Fields map[string]string `json:"fields,omitempty"`
}

// WriteJSON writes v as the response.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// Read reads the request's JSON body. If it cannot, it answers for itself
// and returns false.
func Read[T any](w http.ResponseWriter, r *http.Request) (v T, ok bool) {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&v); err != nil {
		WriteProblem(w, http.StatusBadRequest, "The request could not be read.")
		return v, false
	}
	return v, true
}

// Actor is who is calling. The gate has made sure there is someone.
func Actor(r *http.Request) domain.Actor {
	a, _ := reqctx.Actor(r.Context())
	return a
}

// Query is what the address asks of a list, as its Search T.
func Query[T any](r *http.Request) T {
	f := domain.Filters{}
	for name, values := range r.URL.Query() {
		f[name] = values[0]
	}
	return domain.ReadFilters[T](f)
}

// Place is the caller's address on the internet. The proxy in front says what
// it is; anyone else's word is not taken for it.
func Place(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	ip := net.ParseIP(host)
	if ip == nil || !(ip.IsLoopback() || ip.IsPrivate()) {
		return host
	}
	// The last one is what our proxy added; those before it are the caller's word.
	all := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	if last := strings.TrimSpace(all[len(all)-1]); net.ParseIP(last) != nil {
		return last
	}
	return host
}

// statusClientGone is what the request log shows for a caller who left: nginx's 499.
const statusClientGone = 499

// WriteProblem writes an error body.
func WriteProblem(w http.ResponseWriter, status int, title string) {
	WriteJSON(w, status, Problem{Title: title, Status: status})
}

// Fail writes the response for an error. One it does not recognise is logged
// in full and shown as a plain 500: details never reach the browser.
func (b *Base) Fail(w http.ResponseWriter, r *http.Request, err error) {
	var rule *domain.RuleError
	var fields domain.FieldErrors
	switch {
	case errors.As(err, &fields):
		WriteJSON(w, http.StatusUnprocessableEntity, Problem{
			Title:  "Please check the form.",
			Status: http.StatusUnprocessableEntity,
			Fields: fields,
		})
	case errors.As(err, &rule):
		WriteProblem(w, http.StatusConflict, rule.Message)
	case errors.Is(err, domain.ErrNotFound):
		WriteProblem(w, http.StatusNotFound, "Not found.")
	case errors.Is(err, domain.ErrConflict):
		WriteProblem(w, http.StatusConflict, "That conflicts with an existing record.")
	case errors.Is(err, domain.ErrInvalidInput):
		WriteProblem(w, http.StatusUnprocessableEntity, "The request could not be processed.")
	case errors.Is(err, domain.ErrForbidden):
		WriteProblem(w, http.StatusForbidden, "You are not allowed to do that.")
	case errors.Is(err, domain.ErrTooMany):
		WriteProblem(
			w,
			http.StatusTooManyRequests,
			"Too many tries. Wait a few minutes, then try again.",
		)
	case errors.Is(err, domain.ErrUnauthenticated):
		WriteProblem(w, http.StatusUnauthorized, "Please sign in.")
	case errors.Is(err, context.Canceled) && r.Context().Err() != nil:
		// The caller left before the answer, by moving to another page say:
		// nobody is there to read it, and nothing is wrong on our side.
		w.WriteHeader(statusClientGone)
	case errors.Is(r.Context().Err(), context.Canceled):
		// They left too, and what was cut off says so in words of its own: a query's connection
		// is closed. It may be a fault as well, so it is kept.
		b.Logger.WarnContext(
			r.Context(),
			"failed after the caller left",
			"request_id", reqctx.RequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		w.WriteHeader(statusClientGone)
	default:
		b.Logger.ErrorContext(
			r.Context(),
			"unhandled error",
			"request_id", reqctx.RequestID(r.Context()),
			"method", r.Method,
			"path", r.URL.Path,
			"error", err,
		)
		WriteProblem(w, http.StatusInternalServerError, "Something went wrong on our side.")
	}
}

// ReadFile is the file in a multipart request's "file" field, of at most
// limit bytes. If there is none, it answers for itself and returns false.
func ReadFile(
	w http.ResponseWriter,
	r *http.Request,
	limit int64,
) (name string, body io.Reader, ok bool) {
	// Room for the form around the file; the module checks the file's own size.
	r.Body = http.MaxBytesReader(w, r.Body, limit+64<<10)
	parts, err := r.MultipartReader()
	for err == nil {
		var p *multipart.Part
		if p, err = parts.NextPart(); err == nil && p.FormName() == "file" {
			return p.FileName(), p, true
		}
	}
	WriteProblem(w, http.StatusBadRequest, "Send the file in a form field named file.")
	return "", nil, false
}
