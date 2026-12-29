package postgres

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ktarila/go-web-boilerplate/internal/reqctx"
)

// tracer times each query of a web request, for the request's line in the log.
type tracer struct{}

type runningKey struct{}

// running is a query that has not ended yet.
type running struct {
	name  string
	since time.Time
	tell  reqctx.OnQuery
}

// TraceQueryStart is called by pgx before each query.
func (tracer) TraceQueryStart(
	ctx context.Context,
	_ *pgx.Conn,
	data pgx.TraceQueryStartData,
) context.Context {
	tell := reqctx.QueryListener(ctx)
	if tell == nil {
		return ctx
	}
	return context.WithValue(ctx, runningKey{}, running{queryName(data.SQL), time.Now(), tell})
}

// TraceQueryEnd is called by pgx once the last row has been read.
func (tracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryEndData) {
	if q, ok := ctx.Value(runningKey{}).(running); ok {
		q.tell(q.name, time.Since(q.since))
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
