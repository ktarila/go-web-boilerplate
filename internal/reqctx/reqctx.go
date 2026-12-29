// Package reqctx holds the values middleware puts on a request's context.
package reqctx

import (
	"context"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
)

type key int

const (
	actorKey key = iota
	requestIDKey
	expiryKey
	placeKey
	onQueryKey
)

// WithActor returns a context carrying the signed-in actor.
func WithActor(ctx context.Context, a domain.Actor) context.Context {
	return context.WithValue(ctx, actorKey, a)
}

// Actor is the signed-in actor; false on an anonymous request.
func Actor(ctx context.Context) (domain.Actor, bool) {
	a, ok := ctx.Value(actorKey).(domain.Actor)
	return a, ok
}

// WithExpiry returns a context carrying when the actor's access token expires.
func WithExpiry(ctx context.Context, t time.Time) context.Context {
	return context.WithValue(ctx, expiryKey, t)
}

// Expiry is when the actor's access token expires.
func Expiry(ctx context.Context) time.Time {
	t, _ := ctx.Value(expiryKey).(time.Time)
	return t
}

// WithPlace returns a context carrying the caller's address on the internet.
func WithPlace(ctx context.Context, ip string) context.Context {
	return context.WithValue(ctx, placeKey, ip)
}

// Place is the caller's address, or "" when nobody is calling over the web.
func Place(ctx context.Context) string {
	ip, _ := ctx.Value(placeKey).(string)
	return ip
}

// WithRequestID returns a context carrying the request's id.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

// RequestID is the request's id, or "".
func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey).(string)
	return id
}

// OnQuery hears of a query that has ended: its name in db/queries, and how long
// it took. BEGIN, COMMIT and the like take time too, and have the name "".
type OnQuery func(name string, took time.Duration)

// WithOnQuery returns a context whose queries are reported to fn. A handler may
// make several at once, so fn must be safe to call from any goroutine.
func WithOnQuery(ctx context.Context, fn OnQuery) context.Context {
	return context.WithValue(ctx, onQueryKey, fn)
}

// QueryListener is who to tell about a query, or nil outside a web request.
func QueryListener(ctx context.Context) OnQuery {
	fn, _ := ctx.Value(onQueryKey).(OnQuery)
	return fn
}
