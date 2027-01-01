// Package tracing records the steps of one request, command or job, in the order they ran:
// the handler, the action, the voter and the queries, each with its file and how long it
// took. In development they are kept for the toolbar, and in production they are sent over
// OTLP to the monitoring service.
//
// The shared modules call it, so a feature needs nothing. What a step was given or returned
// is never recorded, nor the text of an error: it may be somebody's personal details.
package tracing

import (
	"context"
	"fmt"
	"net/http"
	"sync"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	sdk "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

// Start records traces until stop. It keeps the newest in recent, unless that is nil, and if
// send is true it sends them to where the standard OTEL_EXPORTER_OTLP_ variables say. Until
// it is called, nothing is recorded. OTEL_TRACES_SAMPLER can record only a share.
func Start(
	ctx context.Context,
	about *resource.Resource,
	recent *Recent,
	send bool,
) (stop func(context.Context) error, err error) {
	options := []sdk.TracerProviderOption{sdk.WithResource(about)}
	if recent != nil {
		options = append(options, sdk.WithSpanProcessor(recent))
	}
	if send {
		exporter, err := otlptracehttp.New(ctx)
		if err != nil {
			return nil, err
		}
		options = append(options, sdk.WithBatcher(exporter))
	}
	detail.Store(recent)
	provider := sdk.NewTracerProvider(options...)
	otel.SetTracerProvider(provider)
	return provider.Shutdown, nil
}

// work is what the steps of one request, command or job have in common.
type work struct {
	mu sync.Mutex
	// open is how many actions are in hand. While it is one, action is that one.
	open   int
	action trace.Span
	// handler is the step of the route's handler, and method its name.
	handler trace.Span
	method  string
	// notified and emailed are how many people it told.
	notified, emailed int
	// queued is the ids of the jobs it queued.
	queued []string
}

// sum puts on the span how many people were told and which jobs were queued, if any were.
func (w *work) sum(span trace.Span) {
	if w == nil {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.notified > 0 {
		span.SetAttributes(attribute.Int("app.notified", w.notified))
	}
	if w.emailed > 0 {
		span.SetAttributes(attribute.Int("app.emailed", w.emailed))
	}
	if len(w.queued) > 0 {
		span.SetAttributes(attribute.StringSlice("app.jobs.queued", w.queued))
	}
}

type workKey struct{}

func workOf(ctx context.Context) *work {
	w, _ := ctx.Value(workKey{}).(*work)
	return w
}

// begin starts a trace, or a part of the one that ctx is in.
func begin(
	ctx context.Context,
	name string,
	kind trace.SpanKind,
	about ...attribute.KeyValue,
) (context.Context, trace.Span) {
	ctx, span := otel.Tracer("app").Start(
		ctx,
		name,
		trace.WithSpanKind(kind),
		trace.WithAttributes(about...),
	)
	if !span.IsRecording() {
		return ctx, span
	}
	return context.WithValue(ctx, workKey{}, &work{}), span
}

// step starts a step of what ctx is in. Outside a trace, such as when the worker looks for
// a job, nothing is recorded.
func step(
	ctx context.Context,
	name string,
	kind trace.SpanKind,
	about ...attribute.KeyValue,
) (context.Context, trace.Span) {
	parent := trace.SpanFromContext(ctx)
	if !parent.IsRecording() {
		return ctx, trace.SpanFromContext(context.Background())
	}
	return parent.TracerProvider().Tracer("app").Start(
		ctx,
		name,
		trace.WithSpanKind(kind),
		trace.WithAttributes(about...),
	)
}

// end ends a step, and says so if it failed: with what type of error, and never its text.
func end(span trace.Span, err error) {
	if err != nil {
		span.SetStatus(codes.Error, "")
		span.SetAttributes(attribute.String("error.type", fmt.Sprintf("%T", err)))
	}
	span.End()
}

// Request starts the trace of a web request. route is its pattern in the route table, never
// the address asked for. done says which status was sent.
func Request(
	ctx context.Context,
	method, route, requestID string,
) (_ context.Context, done func(status int)) {
	ctx, span := begin(
		ctx,
		method+" "+route,
		trace.SpanKindServer,
		attribute.String("http.request.method", method),
		attribute.String("http.route", route),
		attribute.String("app.request_id", requestID),
	)
	return ctx, func(status int) {
		span.SetAttributes(attribute.Int("http.response.status_code", status))
		workOf(ctx).sum(span)
		if status >= http.StatusInternalServerError {
			span.SetStatus(codes.Error, "")
		}
		span.End()
	}
}

// Command starts the trace of a command.
func Command(ctx context.Context, name string) (_ context.Context, done func(error)) {
	ctx, span := begin(ctx, name, trace.SpanKindInternal, attribute.String("app.command", name))
	return ctx, func(err error) {
		workOf(ctx).sum(span)
		end(span, err)
	}
}

// Job starts the trace of one try at a background job. A job that a command runs is part of
// the command's.
func Job(ctx context.Context, kind, id string, try int) (_ context.Context, done func(error)) {
	ctx, span := begin(
		ctx,
		"job "+kind,
		trace.SpanKindConsumer,
		attribute.String("app.job.kind", kind),
		attribute.String("app.job.id", id),
		attribute.Int("app.job.try", try),
	)
	return ctx, func(err error) {
		workOf(ctx).sum(span)
		end(span, err)
	}
}

// Quiet is for bookkeeping, such as looking for a job: what runs with it is no step.
func Quiet(ctx context.Context) context.Context {
	return trace.ContextWithSpan(ctx, trace.SpanFromContext(context.Background()))
}

// Handler makes a route's handler a step of its request.
func Handler(h http.HandlerFunc) http.HandlerFunc {
	if h == nil {
		return nil
	}
	at := PlaceOf(h)
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, span := step(r.Context(), at.short(), trace.SpanKindInternal, at.attributes()...)
		if !span.IsRecording() {
			h(w, r)
			return
		}
		defer span.End()
		if work := workOf(ctx); work != nil {
			work.mu.Lock()
			work.handler, work.method = span, at.function
			work.mu.Unlock()
		}
		h(w, r.WithContext(ctx))
	}
}

// Action makes a transaction a step, under the name of the action that asked for it. Its
// queries belong to the span, which is nil outside a trace. writes is whether it may.
func Action(ctx context.Context, writes bool) (span trace.Span, done func(error)) {
	if !trace.SpanFromContext(ctx).IsRecording() {
		return nil, func(error) {}
	}
	work := workOf(ctx)
	method := ""
	if work != nil {
		work.mu.Lock()
		method = work.method
		work.mu.Unlock()
	}
	path := callers(method)
	if len(path) == 0 {
		return nil, func(error) {}
	}
	at := entry(path, method)
	about := append(
		at.attributes(),
		attribute.String("code.stacktrace", stack(path)),
		attribute.Bool("app.writes", writes),
	)
	_, span = step(ctx, at.short(), trace.SpanKindInternal, about...)
	if work == nil {
		return span, func(err error) { end(span, err) }
	}
	// Go does not say where a method value is from, but the stack does.
	if last := path[len(path)-1]; method != "" && last.function == method {
		work.handler.SetAttributes(last.attributes()...)
	}
	work.enter(span)
	return span, func(err error) {
		work.leave()
		end(span, err)
	}
}

func (w *work) enter(span trace.Span) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.action = nil
	if w.open++; w.open == 1 {
		w.action = span
	}
}

func (w *work) leave() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.open--
	w.action = nil
}

// Voter makes a voter's answer a step. record is the type of what it was asked about. A voter is asked within a transaction, whose context
// does not reach it, so the step goes under the action in hand. If there are several at
// once, nobody can say which, and it goes under what ctx is in.
func Voter(
	ctx context.Context,
	at Place,
	action, record string,
) (done func(granted bool, reason string)) {
	if !trace.SpanFromContext(ctx).IsRecording() {
		return func(bool, string) {}
	}
	if work := workOf(ctx); work != nil {
		work.mu.Lock()
		if work.action != nil {
			ctx = trace.ContextWithSpan(ctx, work.action)
		}
		work.mu.Unlock()
	}
	about := append(
		at.attributes(),
		attribute.String("app.action", action),
		attribute.String("app.record", record),
	)
	_, span := step(ctx, at.short(), trace.SpanKindInternal, about...)
	return func(granted bool, reason string) {
		if detail.Load() != nil && reason != "" {
			span.SetAttributes(attribute.String("app.reason", reason))
		}
		span.SetAttributes(attribute.Bool("app.granted", granted))
		span.End()
	}
}

// Query makes a query a step, by its name in db/queries. One without a name, such as BEGIN,
// is not worth a step, and done is nil for it.
func Query(
	ctx context.Context,
	name, sql string,
	args []any,
) (done func(rows int64, err error)) {
	if name == "" || !trace.SpanFromContext(ctx).IsRecording() {
		return nil
	}
	about := []attribute.KeyValue{
		attribute.String("db.system.name", "postgresql"),
		attribute.String("db.query.summary", name),
	}
	if detail.Load() != nil {
		about = append(about, attribute.String("db.query.text", withoutName(sql)))
	}
	if at, ok := callerIn("internal/store"); ok {
		about = append(about, at.attributes()...)
	}
	_, span := step(ctx, name, trace.SpanKindClient, about...)
	if detail.Load() != nil {
		id := span.SpanContext().SpanID().String()
		note(ctx, func(t *Trace) {
			if len(t.queries) < mostSteps {
				t.queries[id] = asked{withoutName(sql), args}
			}
		})
	}
	return func(rows int64, err error) {
		span.SetAttributes(attribute.Int64("db.response.returned_rows", rows))
		end(span, err)
	}
}

// Call makes a call to another service a step, when it does not go over HTTP, as Outgoing has
// those. name is one of a few, such as "mail server".
func Call(ctx context.Context, name string) (_ context.Context, done func(error)) {
	if !trace.SpanFromContext(ctx).IsRecording() {
		return ctx, func(error) {}
	}
	_, about := asker(ctx, name)
	ctx, span := step(ctx, name, trace.SpanKindClient, about...)
	return ctx, func(err error) { end(span, err) }
}

// asker is the name and place of the method of ours that is calling a service, or otherwise
// if a library is calling from a goroutine of its own, where nobody can say.
func asker(ctx context.Context, otherwise string) (name string, about []attribute.KeyValue) {
	method := ""
	if work := workOf(ctx); work != nil {
		work.mu.Lock()
		method = work.method
		work.mu.Unlock()
	}
	path := callers(method)
	if len(path) == 0 {
		return otherwise, nil
	}
	at := entry(path, method)
	return at.short(), append(at.attributes(), attribute.String("code.stacktrace", stack(path)))
}
