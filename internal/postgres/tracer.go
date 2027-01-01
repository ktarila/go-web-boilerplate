package postgres

import (
	"context"
	"strings"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"go.opentelemetry.io/otel/trace"

	"github.com/ktarila/go-web-boilerplate/internal/reqctx"
	"github.com/ktarila/go-web-boilerplate/internal/tracing"
)

// tracer times each query: for the metrics, for the trace it is part of, and for the line in
// the log of the web request that made it, if one did.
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
	// done ends its step in the trace, or is nil.
	done func(rows int64, err error)
}

// TraceQueryStart is called by pgx before each query.
func (t *tracer) TraceQueryStart(
	ctx context.Context,
	_ *pgx.Conn,
	data pgx.TraceQueryStartData,
) context.Context {
	name := queryName(data.SQL)
	tell, done := reqctx.QueryListener(ctx), tracing.Query(ctx, name, data.SQL, data.Args)
	if tell == nil && done == nil && t.all.Load() == nil {
		return ctx
	}
	return context.WithValue(ctx, runningKey{}, running{name, time.Now(), tell, done})
}

// TraceQueryEnd is called by pgx once the last row has been read.
func (t *tracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	q, ok := ctx.Value(runningKey{}).(running)
	if !ok {
		return
	}
	took := time.Since(q.since)
	if q.done != nil {
		q.done(data.CommandTag.RowsAffected(), data.Err)
	}
	if q.tell != nil {
		q.tell(q.name, took)
	}
	if all := t.all.Load(); all != nil {
		(*all)(q.name, took, data.Err != nil)
	}
}

// within has the queries of a transaction be steps of the action that asked for it. They are
// given the context from outside it, which is the handler's.
type within struct {
	tx     pgx.Tx
	action trace.Span
}

func (w within) Exec(
	ctx context.Context,
	sql string,
	args ...any,
) (pgconn.CommandTag, error) {
	return w.tx.Exec(trace.ContextWithSpan(ctx, w.action), sql, args...)
}

func (w within) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return w.tx.Query(trace.ContextWithSpan(ctx, w.action), sql, args...)
}

func (w within) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return w.tx.QueryRow(trace.ContextWithSpan(ctx, w.action), sql, args...)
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
