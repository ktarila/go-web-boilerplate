package server

import (
	"log/slog"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"go.opentelemetry.io/otel"
	sdk "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/ktarila/go-web-boilerplate/internal/apptest"
	"github.com/ktarila/go-web-boilerplate/internal/server/core"
	"github.com/ktarila/go-web-boilerplate/internal/tracing"
)

// steps are those of the newest request to a route, as "within > step".
func steps(t *testing.T, all tracetest.SpanStubs, route string) (path []string, text string) {
	t.Helper()
	var request tracetest.SpanStub
	for _, s := range all {
		if s.Name == route {
			request = s
		}
	}
	names := map[string]string{}
	var mine tracetest.SpanStubs
	for _, s := range all {
		if s.SpanContext.TraceID() == request.SpanContext.TraceID() {
			mine = append(mine, s)
			names[s.SpanContext.SpanID().String()] = s.Name
		}
	}
	var b strings.Builder
	for _, s := range mine {
		if within := names[s.Parent.SpanID().String()]; within != "" {
			path = append(path, within+" > "+s.Name)
		}
		b.WriteString(s.Name + "\n")
		for _, a := range s.Attributes {
			b.WriteString("  " + string(a.Key) + "=" + a.Value.Emit() + "\n")
		}
	}
	return path, b.String()
}

func TestATraceFollowsARequestThroughTheLayers(t *testing.T) {
	a, b := start(t)
	// Other tests' requests are recorded too, while this one runs, and left alone.
	recorded, before := tracetest.NewInMemoryExporter(), otel.GetTracerProvider()
	otel.SetTracerProvider(sdk.NewTracerProvider(sdk.WithSyncer(recorded)))
	t.Cleanup(func() { otel.SetTracerProvider(before) })

	a.User("traced-admin@example.com", "admin")
	colleague := a.User("traced-colleague@example.com")
	b.signIn("traced-admin@example.com")
	resp, v := b.do(
		"PUT",
		"/api/v1/admin/users/"+colleague+"/active",
		`{"active":false}`,
	)
	if resp.StatusCode >= 300 {
		t.Fatalf("%s %v", resp.Status, v)
	}

	route := "PUT /api/v1/admin/users/{id}/active"
	path, text := steps(t, recorded.GetSpans(), route)
	for _, want := range []string{
		route + " > api.Handlers.setActive",
		"api.Handlers.setActive > users.Users.SetActive",
		"users.Users.SetActive > users.Vote",
		"users.Users.SetActive > SetUserActive",
	} {
		if !slices.Contains(path, want) {
			t.Errorf("no step %q in:\n%s", want, strings.Join(path, "\n"))
		}
	}
	for _, want := range []string{
		"code.file.path=internal/server/api/users.go",
		"code.file.path=internal/users/actions.go",
		"code.file.path=internal/users/voter.go",
		"app.granted=true",
		"http.response.status_code=20",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("no %s in:\n%s", want, text)
		}
	}
	for _, private := range []string{colleague, "example.com", "SELECT"} {
		if strings.Contains(text, private) {
			t.Errorf("%q is in the trace:\n%s", private, text)
		}
	}
	_, signIn := steps(t, recorded.GetSpans(), "POST /api/v1/auth/session")
	if strings.Contains(signIn, apptest.Password) {
		t.Error("the password is in the trace")
	}
}

func TestTheToolbarIsOnlyForDevelopment(t *testing.T) {
	a := apptest.New(t)
	recent := &tracing.Recent{}
	provider := sdk.NewTracerProvider(sdk.WithSpanProcessor(recent))
	ctx, span := provider.Tracer("test").Start(t.Context(), "job reminders")
	span.End()

	ask := func(env string) (int, string, string) {
		t.Helper()
		a.Config.Env = env
		h, err := New(core.Base{
			App:    a.App,
			Logger: slog.New(slog.DiscardHandler),
			Traces: recent,
		})
		if err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequestWithContext(ctx, "GET", "/api/v1/app", nil))
		timing := w.Header().Get("Server-Timing")
		w = httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequestWithContext(ctx, "GET", "/api/dev/traces", nil))
		return w.Code, w.Body.String(), timing
	}

	code, body, timing := ask("dev")
	if code != 200 || !strings.Contains(body, "job reminders") || timing == "" {
		t.Errorf("in development: %d %s, %q", code, body, timing)
	}
	code, body, timing = ask("prod")
	if code != 404 || strings.Contains(body, "job reminders") || timing != "" {
		t.Errorf("in production: %d %s, %q", code, body, timing)
	}
}
