package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"mime"
	"net/http"
	"net/url"
	"slices"

	"github.com/ktarila/go-web-boilerplate/internal/tracing"
)

const (
	// mostRead is how much of a body is looked at, and mostShown how much of it is kept.
	mostRead  = 512 << 10
	mostShown = 32 << 10
)

// exchanged serves a request and keeps what was sent and answered, for the Dev toolbar.
func exchanged(next http.Handler, w http.ResponseWriter, r *http.Request) {
	sent := &keeper{}
	if r.Body != nil {
		r.Body = struct {
			io.Reader
			io.Closer
		}{io.TeeReader(r.Body, sent), r.Body}
	}
	kept := &keptWriter{ResponseWriter: w}
	// When it panics too, which the request log has already answered by now.
	defer func() {
		tracing.Exchanged(r.Context(), tracing.Exchange{
			Method:   r.Method,
			Path:     r.URL.Path,
			Query:    withoutSecrets(r.URL.Query()),
			Sent:     shown(r.Header.Get("Content-Type"), sent),
			Answered: shown(w.Header().Get("Content-Type"), &kept.body),
		})
	}()
	next.ServeHTTP(kept, r)
}

// keeper counts what is written to it, and keeps the start.
type keeper struct {
	start bytes.Buffer
	size  int64
}

func (k *keeper) Write(b []byte) (int, error) {
	k.size += int64(len(b))
	if left := mostRead + 1 - k.start.Len(); left > 0 {
		k.start.Write(b[:min(left, len(b))])
	}
	return len(b), nil
}

type keptWriter struct {
	http.ResponseWriter
	body keeper
}

func (w *keptWriter) Write(b []byte) (int, error) {
	n, err := w.ResponseWriter.Write(b)
	_, _ = w.body.Write(b[:n])
	return n, err
}

// Unwrap lets http.ResponseController reach the connection, which a stream flushes.
func (w *keptWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// shown is a body as the toolbar shows it: JSON and forms, with the secrets in them hidden,
// and of anything else only what it is. One it cannot read whole is not shown, as it could not
// tell what to hide.
func shown(contentType string, k *keeper) tracing.Body {
	out := tracing.Body{Size: k.size}
	kind, _, _ := mime.ParseMediaType(contentType)
	if kind == "" && json.Valid(k.start.Bytes()) {
		kind = "application/json" // core.Read does not ask for it to be said
	}
	out.Type = kind
	if k.size == 0 || k.size > mostRead {
		return out
	}
	switch kind {
	case "application/json", "application/problem+json", "application/ld+json":
		var v any
		d := json.NewDecoder(&k.start)
		d.UseNumber()
		if d.Decode(&v) != nil {
			return out
		}
		pretty, err := json.MarshalIndent(hide(v), "", "  ")
		if err != nil {
			return out
		}
		out.Text = string(pretty)
	case "application/x-www-form-urlencoded":
		form, err := url.ParseQuery(k.start.String())
		if err != nil {
			return out
		}
		for _, f := range withoutSecrets(form) {
			out.Text += f.Name + "=" + f.Value + "\n"
		}
	}
	if len(out.Text) > mostShown {
		out.Text = fmt.Sprintf(
			"%s\n… and %d more characters",
			out.Text[:mostShown],
			len(out.Text)-mostShown,
		)
	}
	return out
}

// hide replaces each secret in a JSON value, by its name.
func hide(v any) any {
	switch v := v.(type) {
	case map[string]any:
		for name, inner := range v {
			v[name] = hide(inner)
			if !tracing.Secret(name) {
				continue
			}
			switch inner.(type) {
			case string, json.Number:
				v[name] = tracing.Hidden
			}
		}
	case []any:
		for i := range v {
			v[i] = hide(v[i])
		}
	}
	return v
}

func withoutSecrets(values url.Values) []tracing.Field {
	out := []tracing.Field{}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		for _, value := range values[name] {
			if tracing.Secret(name) {
				value = tracing.Hidden
			}
			out = append(out, tracing.Field{Name: name, Value: value})
		}
	}
	return out
}
