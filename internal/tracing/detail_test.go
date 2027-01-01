package tracing_test

import (
	"strings"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/sdk/resource"
	sdk "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/ktarila/go-web-boilerplate/internal/tracing"
)

func TestWhoWasToldIsKept(t *testing.T) {
	before := otel.GetTracerProvider()
	t.Cleanup(func() { otel.SetTracerProvider(before) })
	recent := &tracing.Recent{}
	if _, err := tracing.Start(t.Context(), resource.Empty(), recent, false); err != nil {
		t.Fatal(err)
	}
	ctx, done := tracing.Request(t.Context(), "POST", "/cases", "the-request")
	email := func(to string) func() tracing.Told {
		return func() tracing.Told {
			return tracing.Told{Title: "A new case", To: []string{to}}
		}
	}
	tracing.Tell(ctx, "email", 1, email("ada@example.com"))
	tracing.Tell(ctx, "email", 1, email("bola@example.com"))
	tracing.Tell(t.Context(), "email", 1, email("nobody@example.com")) // outside any request
	tracing.Access(ctx, func() tracing.Gate { return tracing.Gate{Who: "ada", Allowed: true} })
	done(200)
	got := recent.List()[0]
	if len(got.Told) != 1 || len(got.Told[0].To) != 2 || got.Gate == nil || got.Gate.Who != "ada" {
		t.Errorf("%+v, %+v", got.Told, got.Gate)
	}
}

// Production sends its traces away, so they say how many people and which roles, and not who.
func TestATraceSaysHowManyWereToldAndNotWho(t *testing.T) {
	before := otel.GetTracerProvider()
	t.Cleanup(func() { otel.SetTracerProvider(before) })
	if _, err := tracing.Start(t.Context(), resource.Empty(), nil, false); err != nil {
		t.Fatal(err)
	}
	sent := tracetest.NewInMemoryExporter()
	otel.SetTracerProvider(sdk.NewTracerProvider(sdk.WithSyncer(sent)))

	ctx, done := tracing.Request(t.Context(), "POST", "/cases", "the-request")
	tracing.Access(ctx, func() tracing.Gate {
		return tracing.Gate{Who: "user ada", Needs: "any role", Holds: []string{"editor"}}
	})
	for range 2 {
		tracing.Tell(ctx, "email", 1, func() tracing.Told {
			t.Error("it was asked who was told")
			return tracing.Told{}
		})
	}
	tracing.Tell(ctx, "app", 3, func() tracing.Told { return tracing.Told{} })
	tracing.Queued(ctx, "export", "job-9")
	tracing.Voter(ctx, tracing.PlaceOf(vote), "see", "cases.Case")(false, "Ada closed it.")
	done(200)

	var all strings.Builder
	for _, span := range sent.GetSpans() {
		for _, a := range span.Attributes {
			all.WriteString(string(a.Key) + "=" + a.Value.Emit() + "\n")
		}
	}
	for _, want := range []string{
		"app.emailed=2",
		"app.notified=3",
		"job-9",
		"app.gate.needs=any role",
		"editor",
		"app.gate.allowed=false",
		"app.record=cases.Case",
	} {
		if !strings.Contains(all.String(), want) {
			t.Errorf("no %s in:\n%s", want, all.String())
		}
	}
	if strings.Contains(strings.ToLower(all.String()), "ada") {
		t.Errorf("it says who:\n%s", all.String())
	}
}

// A page of rows asks about hundreds of buttons, so in production that must cost nothing.
func TestAButtonCostsNothingInProduction(t *testing.T) {
	ctx, span := sdk.NewTracerProvider().Tracer("test").Start(t.Context(), "GET /users")
	defer span.End()
	at := tracing.PlaceOf(TestAButtonCostsNothingInProduction)
	if n := testing.AllocsPerRun(100, func() {
		tracing.Offered(ctx, at, "user.edit", "User", false, "Ask an admin.")
	}); n != 0 {
		t.Errorf("it took %v pieces of memory", n)
	}
}
