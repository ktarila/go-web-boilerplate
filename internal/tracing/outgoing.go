package tracing

import (
	"io"
	"net/http"
	"strconv"
	"sync"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// Every request that the app sends to another service is a step, without the code that sends
// it knowing: an http.Client with no Transport of its own, here or in a library, uses this one.
// Outside a trace it only passes the request on.
func init() { http.DefaultTransport = Outgoing(http.DefaultTransport) }

// Outgoing makes a step of each request that a sender sends. It is only for a library that
// brings a sender of its own.
func Outgoing(sender http.RoundTripper) http.RoundTripper { return outgoing{sender} }

type outgoing struct{ http.RoundTripper }

// RoundTrip sends the request. The step has the service's name and the method of ours that
// asked, and never the address, which may hold somebody's personal details.
func (o outgoing) RoundTrip(r *http.Request) (*http.Response, error) {
	ctx := r.Context()
	if !trace.SpanFromContext(ctx).IsRecording() {
		return o.RoundTripper.RoundTrip(r)
	}
	name, about := asker(ctx, r.Method+" "+r.URL.Hostname())
	about = append(
		about,
		attribute.String("http.request.method", r.Method),
		attribute.String("server.address", r.URL.Hostname()),
	)
	_, span := step(ctx, name, trace.SpanKindClient, about...)
	resp, err := o.RoundTripper.RoundTrip(r)
	if err != nil {
		end(span, err)
		return resp, err
	}
	span.SetAttributes(attribute.Int("http.response.status_code", resp.StatusCode))
	// Less than 500 may be what was expected, such as 404 for somebody with no picture.
	if resp.StatusCode >= http.StatusInternalServerError {
		span.SetStatus(codes.Error, "")
		span.SetAttributes(attribute.String("error.type", strconv.Itoa(resp.StatusCode)))
	}
	if _, both := resp.Body.(io.Writer); both || resp.Body == http.NoBody {
		span.End() // a WebSocket, which lasts, or nothing to read
		return resp, nil
	}
	resp.Body = &answer{ReadCloser: resp.Body, over: sync.OnceFunc(func() { span.End() })}
	return resp, nil
}

// CloseIdleConnections passes on what http.Client asks for.
func (o outgoing) CloseIdleConnections() {
	if c, ok := o.RoundTripper.(interface{ CloseIdleConnections() }); ok {
		c.CloseIdleConnections()
	}
}

// answer ends the step once the answer has been read, or given up.
type answer struct {
	io.ReadCloser
	over func()
}

func (a *answer) Read(b []byte) (int, error) {
	n, err := a.ReadCloser.Read(b)
	if err != nil {
		a.over()
	}
	return n, err
}

func (a *answer) Close() error {
	defer a.over()
	return a.ReadCloser.Close()
}
