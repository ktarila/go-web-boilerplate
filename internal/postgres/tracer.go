package postgres

import (
	"context"
	"strings"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ktarila/go-web-boilerplate/internal/reqctx"
)

// tracer times each query: for the metrics, and for the line in the log of the web
// request that made it, if one did.
type tracer struct {
	all atomic.Pointer[func(name string, took time.Duration, failed bool)]
}

type runningKey struct{}

// running is a query that has not ended yet.
type running struct {
	name  string
	since time.Time
	// tell is the web request, or nil.
	tell reqctx.OnQuery
}

// TraceQueryStart is called by pgx before each query.
func (t *tracer) TraceQueryStart(
	ctx context.Context,
	_ *pgx.Conn,
	data pgx.TraceQueryStartData,
) context.Context {
	tell := reqctx.QueryListener(ctx)
	if tell == nil && t.all.Load() == nil {
		return ctx
	}
	return context.WithValue(ctx, runningKey{}, running{queryName(data.SQL), time.Now(), tell})
}

// TraceQueryEnd is called by pgx once the last row has been read.
func (t *tracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	q, ok := ctx.Value(runningKey{}).(running)
	if !ok {
		return
	}
	took := time.Since(q.since)
	if q.tell != nil {
		q.tell(q.name, took)
	}
	if all := t.all.Load(); all != nil {
		(*all)(q.name, took, data.Err != nil)
	}
}

// queryName is the name a query has in db/queries, which sqlc keeps as its first
// line, or "" for one that is not from there.
func queryName(sql string) string {
	rest, ok := strings.CutPrefix(sql, "-- name: ")
	if !ok {
		return ""
	}
	name, _, _ := strings.Cut(rest, " ")
	return name
}
