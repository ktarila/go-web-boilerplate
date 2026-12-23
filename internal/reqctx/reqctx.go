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
