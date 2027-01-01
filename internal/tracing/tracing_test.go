package tracing_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	sdk "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/ktarila/go-web-boilerplate/internal/tracing"
)

func record(t *testing.T) *tracetest.InMemoryExporter {
	t.Helper()
	steps, before := tracetest.NewInMemoryExporter(), otel.GetTracerProvider()
	otel.SetTracerProvider(sdk.NewTracerProvider(sdk.WithSyncer(steps)))
	t.Cleanup(func() { otel.SetTracerProvider(before) })
	return steps
}

func values(s tracetest.SpanStub) map[string]string {
	out := map[string]string{}
	for _, a := range s.Attributes {
		out[string(a.Key)] = a.Value.Emit()
	}
	return out
}

type cases struct{}

func (*cases) open(ctx context.Context) error {
	_, done := tracing.Action(ctx, true)
	err := errors.New("aisha@example.com is not known")
	done(err)
	return err
}

func (c *cases) handle(_ http.ResponseWriter, r *http.Request) {
	_ = func() error { return c.open(r.Context()) }()
}

func vote() {}

func TestAStepSaysWhereItIs(t *testing.T) {
	steps := record(t)
	ctx, done := tracing.Request(t.Context(), "GET", "/cases/{id}", "the-request")
	r := httptest.NewRequestWithContext(ctx, "GET", "/cases/5", nil)
	tracing.Handler((&cases{}).handle)(httptest.NewRecorder(), r)
	done(http.StatusNotFound)

	got := steps.GetSpans()
	if len(got) != 3 {
		t.Fatalf("%d steps", len(got))
	}
	action, handler, request := got[0], got[1], got[2]
	if request.Name != "GET /cases/{id}" || request.Status.Code == codes.Error {
		t.Errorf("request: %s, %v", request.Name, request.Status)
	}
	if handler.Name != "tracing_test.cases.handle" || action.Name != "tracing_test.cases.open" {
		t.Errorf("the steps are %q and %q", handler.Name, action.Name)
	}
	if handler.Parent.SpanID() != request.SpanContext.SpanID() ||
		action.Parent.SpanID() != handler.SpanContext.SpanID() {
		t.Error("the steps are not within one another")
	}
	const file = "internal/tracing/tracing_test.go"
	for _, step := range []tracetest.SpanStub{action, handler} {
		if v := values(step); v["code.file.path"] != file || v["code.line.number"] == "0" {
			t.Errorf("%s is at %v", step.Name, v)
		}
	}
	if path := values(action)["code.stacktrace"]; strings.Count(path, file) != 2 {
		t.Errorf("the way there is\n%s", path)
	}
	if action.Status.Code != codes.Error || action.Status.Description != "" {
		t.Errorf("a failed action: %+v", action.Status)
	}
	for _, step := range got {
		for name, value := range values(step) {
			if strings.Contains(value, "aisha") || strings.Contains(value, "/cases/5") {
				t.Errorf("%s has %s=%q", step.Name, name, value)
			}
		}
	}
}

func TestAVoterIsUnderTheOneActionInHand(t *testing.T) {
	steps := record(t)
	ctx, end := tracing.Command(t.Context(), "case:close")
	ask := func() { tracing.Voter(ctx, tracing.PlaceOf(vote), "close", "cases.Case")(false, "") }

	first, endFirst := tracing.Action(ctx, true)
	ask()
	_, endSecond := tracing.Action(ctx, false)
	ask() // of which? nobody can say
	endSecond(nil)
	endFirst(nil)
	ask()
	end(nil)

	var under []bool
	for _, s := range steps.GetSpans() {
		if s.Name != "tracing_test.vote" {
			continue
		}
		under = append(under, s.Parent.SpanID() == first.SpanContext().SpanID())
		if v := values(s); v["app.granted"] != "false" || v["app.action"] != "close" ||
			v["code.file.path"] != "internal/tracing/tracing_test.go" {
			t.Errorf("the voter's step has %v", v)
		}
	}
	if len(under) != 3 || !under[0] || under[1] || under[2] {
		t.Errorf("under the first action: %v", under)
	}
}

func TestNothingIsRecordedOutsideATrace(t *testing.T) {
	steps := record(t)
	span, done := tracing.Action(t.Context(), true)
	done(nil)
	tracing.Voter(t.Context(), tracing.PlaceOf(vote), "close", "cases.Case")(true, "")
	ctx, end := tracing.Command(t.Context(), "job:run")
	_, done = tracing.Action(tracing.Quiet(ctx), true)
	done(nil)
	if len(steps.GetSpans()) != 0 {
		t.Error("bookkeeping is a step")
	}
	end(nil)
	steps.Reset()
	if tracing.Query(t.Context(), "ClaimJob", "", nil) != nil || span != nil || len(steps.GetSpans()) != 0 {
		t.Error("the worker looking for a job is a trace")
	}
}
