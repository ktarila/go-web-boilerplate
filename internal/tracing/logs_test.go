package tracing_test

import (
	"errors"
	"log/slog"
	"strings"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/sdk/resource"

	"github.com/ktarila/go-web-boilerplate/internal/tracing"
)

func TestALineIsKeptWithTheJobThatWroteIt(t *testing.T) {
	before := otel.GetTracerProvider()
	t.Cleanup(func() { otel.SetTracerProvider(before) })
	recent := &tracing.Recent{}
	stop, err := tracing.Start(t.Context(), resource.Empty(), recent, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = stop(t.Context()) })
	logger := slog.New(recent.Logs()).With("module", "cases").WithGroup("case")

	first, done := tracing.Job(t.Context(), "reminders", "1", 1)
	second, doneToo := tracing.Job(t.Context(), "letters", "2", 1)
	logger.DebugContext(second, "sending", "id", 7, slog.Group("to", "city", "Jos"))
	logger.Info("whose is this?")
	logger.InfoContext(t.Context(), "nobody's")
	done(nil)
	doneToo(nil)
	logger.WarnContext(first, "job failed", "error", errors.New("no such case")) // after it

	got := map[string]tracing.Trace{}
	for _, trace := range recent.List() {
		got[trace.Name] = trace
	}
	letters, reminders := got["job letters"].Logs, got["job reminders"].Logs
	if len(letters) != 1 || len(reminders) != 1 {
		t.Fatalf("%+v and %+v", letters, reminders)
	}
	var said []string
	for _, f := range letters[0].Fields {
		said = append(said, f.Name+"="+f.Value)
	}
	if got := strings.Join(said, " "); got != "module=cases case.id=7 case.to.city=Jos" {
		t.Errorf("the fields are %s", got)
	}
	if l := reminders[0]; l.Level != "WARN" || l.Message != "job failed" ||
		l.File != "internal/tracing/logs_test.go" || l.Line == 0 ||
		l.Fields[1].Value != "no such case" {
		t.Errorf("%+v", l)
	}
}
