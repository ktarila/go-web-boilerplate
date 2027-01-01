package tracing

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"go.opentelemetry.io/otel/trace"

	"github.com/ktarila/go-web-boilerplate/internal/reqctx"
)

// mostLines is how many lines of the log are kept for each trace.
const mostLines = 200

// Line is one line of the log, written while a request or a job was at work.
type Line struct {
	From    float64 `json:"from"` // milliseconds since the trace began
	Level   string  `json:"level"`
	Message string  `json:"message"`
	Fields  []Field `json:"fields,omitempty"`
	File    string  `json:"file,omitempty"`
	Line    int     `json:"line,omitempty"`
}

// Field is a name and a value of a line.
type Field struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Logs is a handler that keeps each line with the request or job that wrote it. It knows
// which by the context, so a line has to be written with InfoContext, and not with Info.
func (r *Recent) Logs() slog.Handler { return logs{recent: r} }

type logs struct {
	recent *Recent
	fields []Field
	group  string // put before each name, and "" or ending in a dot
}

// Enabled takes debug lines too, which the terminal shows only with --verbose.
func (h logs) Enabled(ctx context.Context, _ slog.Level) bool {
	return reqctx.RequestID(ctx) != "" || trace.SpanContextFromContext(ctx).IsValid()
}

func (h logs) Handle(ctx context.Context, rec slog.Record) error {
	line := Line{
		Level:   rec.Level.String(),
		Message: rec.Message,
		Fields:  slices.Clone(h.fields),
	}
	rec.Attrs(func(a slog.Attr) bool {
		line.Fields = appendField(line.Fields, h.group, a)
		return true
	})
	if at := framesAt(rec.PC); rec.PC != 0 && len(at) > 0 {
		line.File, line.Line = at[0].at.file, at[0].at.line
	}
	h.recent.keep(ctx, rec.Time, line)
	return nil
}

func (h logs) WithAttrs(attrs []slog.Attr) slog.Handler {
	h.fields = slices.Clone(h.fields)
	for _, a := range attrs {
		h.fields = appendField(h.fields, h.group, a)
	}
	return h
}

func (h logs) WithGroup(name string) slog.Handler {
	if name != "" {
		h.group += name + "."
	}
	return h
}

func appendField(to []Field, group string, a slog.Attr) []Field {
	v := a.Value.Resolve()
	if v.Kind() != slog.KindGroup {
		if a.Key == "" {
			return to
		}
		return append(to, Field{group + a.Key, fmt.Sprint(v.Any())})
	}
	if a.Key != "" {
		group += a.Key + "."
	}
	for _, inner := range v.Group() {
		to = appendField(to, group, inner)
	}
	return to
}

func (r *Recent) keep(ctx context.Context, at time.Time, line Line) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if t := r.of(ctx); t != nil && len(t.Logs) < mostLines {
		line.From = float64(at.Sub(t.At).Microseconds()) / 1000
		t.Logs = append(t.Logs, line)
	}
}
