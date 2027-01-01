package tracing_test

import (
	"errors"
	"strings"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/sdk/resource"

	"github.com/ktarila/go-web-boilerplate/internal/tracing"
)

func TestRecentTraces(t *testing.T) {
	before := otel.GetTracerProvider()
	t.Cleanup(func() { otel.SetTracerProvider(before) })
	recent := &tracing.Recent{}
	stop, err := tracing.Start(t.Context(), resource.Empty(), recent, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = stop(t.Context()) })

	ctx, done := tracing.Request(t.Context(), "GET", "/cases", "the-request")
	_, acted := tracing.Action(ctx, false)
	tracing.Voter(ctx, tracing.PlaceOf(vote), "see", "cases.Case")(false, "It is closed.")
	query := tracing.Query(ctx, "ListCases", "-- name: ListCases :many\nSELECT 1", []any{
		"ada",
		nil,
	})
	query(2, errors.New("no such table"))
	acted(nil)
	if len(recent.List()) != 0 {
		t.Error("a request in hand is listed")
	}
	done(403)

	list := recent.List()
	if len(list) != 1 || len(list[0].Steps) != 3 {
		t.Fatalf("%+v", list)
	}
	trace := list[0]
	if trace.Kind != "request" || trace.Status != 403 || trace.RequestID != "the-request" {
		t.Errorf("%+v", trace)
	}
	for _, s := range trace.Steps {
		switch s.Kind {
		case "action":
			if s.Path == "" || s.Line == 0 {
				t.Errorf("%+v", s)
			}
		case "voter":
			if s.Granted || s.Asked != "see" || s.Within == "" ||
				s.Record != "cases.Case" || s.Reason != "It is closed." {
				t.Errorf("%+v", s)
			}
		case "query":
			if s.SQL != "SELECT 1" || s.Error == "" || s.Rows != 2 ||
				strings.Join(s.Values, " ") != "ada NULL" {
				t.Errorf("%+v", s)
			}
		default:
			t.Errorf("%+v", s)
		}
	}
	var out strings.Builder
	trace.Write(&out)
	for _, want := range []string{
		"GET /cases",
		"refused see",
		"    tracing_test.vote",
		"ListCases",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("no %q in:\n%s", want, out.String())
		}
	}

	for range 150 {
		_, done := tracing.Job(t.Context(), "reminders", "5", 1)
		done(nil)
	}
	if list = recent.List(); len(list) != 100 || list[0].Kind != "job" {
		t.Errorf("%d are kept", len(list))
	}
}
