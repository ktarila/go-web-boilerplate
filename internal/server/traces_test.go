package server

import (
	"context"
	"log/slog"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/sdk/resource"
	sdk "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/ktarila/go-web-boilerplate/internal/apptest"
	"github.com/ktarila/go-web-boilerplate/internal/server/core"
	"github.com/ktarila/go-web-boilerplate/internal/tracing"
)

var recording sync.Mutex

// record sends the traces of the whole program to one test, until it ends. Those tests take
// turns. The requests of any other test that runs meanwhile are recorded too.
func record(t *testing.T, to sdk.TracerProviderOption) {
	t.Helper()
	recording.Lock()
	before := otel.GetTracerProvider()
	otel.SetTracerProvider(sdk.NewTracerProvider(to))
	t.Cleanup(func() {
		otel.SetTracerProvider(before)
		recording.Unlock()
	})
}

// recordInDetail is record as in development, with who called and why they were refused.
func recordInDetail(t *testing.T) *tracing.Recent {
	t.Helper()
	recording.Lock()
	recent, before := &tracing.Recent{}, otel.GetTracerProvider()
	start := func(to *tracing.Recent) {
		if _, err := tracing.Start(context.Background(), resource.Empty(), to, false); err != nil {
			t.Error(err)
		}
	}
	start(recent)
	t.Cleanup(func() {
		start(nil) // no longer in detail
		otel.SetTracerProvider(before)
		recording.Unlock()
	})
	return recent
}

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
	recorded := tracetest.NewInMemoryExporter()
	record(t, sdk.WithSyncer(recorded))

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
		"app.gate.needs=one of the roles admin",
		"http.response.status_code=20",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("no %s in:\n%s", want, text)
		}
	}
	for _, private := range []string{
		colleague,
		"example.com",
		"SELECT",
		"app.reason",
	} {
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

	const here = "127.0.0.1:5000"
	ask := func(env, from, host string) (int, string, string) {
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
		r := httptest.NewRequestWithContext(ctx, "GET", "/api/dev/traces", nil)
		r.RemoteAddr, r.Host = from, host
		h.ServeHTTP(w, r)
		return w.Code, w.Body.String(), timing
	}

	code, body, timing := ask("dev", here, "localhost:5173")
	if code != 200 || !strings.Contains(body, "job reminders") || timing == "" {
		t.Errorf("in development: %d %s, %q", code, body, timing)
	}
	if code, body, _ = ask("dev", "192.168.1.20:5000", "localhost:5173"); code != 404 {
		t.Errorf("another computer: %d %s", code, body)
	}
	if code, body, _ = ask("dev", here, "elsewhere.example"); code != 404 {
		t.Errorf("a name that is not this computer's: %d %s", code, body)
	}
	code, body, timing = ask("prod", here, "localhost:5173")
	if code != 404 || strings.Contains(body, "job reminders") || timing != "" {
		t.Errorf("in production: %d %s, %q", code, body, timing)
	}
}

func TestTheToolbarHasTheLogOfEachRequest(t *testing.T) {
	a := apptest.New(t)
	recent := recordInDetail(t)
	h, err := New(core.Base{App: a.App, Logger: slog.New(recent.Logs()), Traces: recent})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"first-request", "second-request"} {
		r := httptest.NewRequestWithContext(t.Context(), "GET", "/api/v1/app", nil)
		r.Header.Set("X-Request-Id", id)
		h.ServeHTTP(httptest.NewRecorder(), r)
	}
	found := 0
	for _, trace := range recent.List() {
		if trace.RequestID != "first-request" && trace.RequestID != "second-request" {
			continue
		}
		found++
		if len(trace.Logs) != 1 || trace.Logs[0].Message != "request" ||
			trace.Logs[0].File != "internal/server/middleware/middleware.go" ||
			!slices.Contains(trace.Logs[0].Fields, tracing.Field{
				Name:  "request_id",
				Value: trace.RequestID,
			}) {
			t.Errorf("%s has the lines %+v", trace.RequestID, trace.Logs)
		}
	}
	if found != 2 {
		t.Errorf("%d of the 2 requests are listed", found)
	}
}

func TestTheToolbarSaysWhoWasLetIn(t *testing.T) {
	a, b := start(t)
	recent := recordInDetail(t)
	user := a.User("gate-user@example.com")
	admin := a.User("gate-admin@example.com", "admin")

	b.do("GET", "/api/v1/app", "")
	b.do("GET", "/api/v1/me", "")
	b.signIn("gate-user@example.com")
	b.do("GET", "/api/v1/admin/users", "")
	b.signIn("gate-admin@example.com")
	b.do("PUT", "/api/v1/admin/users/"+admin+"/active", `{"active":false}`)

	// Other tests' requests are there too, so each is found by who made it.
	find := func(route, who string) tracing.Trace {
		t.Helper()
		for _, trace := range recent.List() {
			if trace.Name == route && trace.Gate != nil && trace.Gate.Who == who {
				return trace
			}
		}
		t.Fatalf("no %s by %s", route, who)
		return tracing.Trace{}
	}
	if g := find("GET /api/v1/app", "nobody signed in").Gate; !g.Allowed {
		t.Errorf("a public route: %+v", g)
	}
	if g := find("GET /api/v1/me", "nobody signed in").Gate; g.Allowed ||
		g.Needs != "any signed-in user" {
		t.Errorf("nobody: %+v", g)
	}
	g := find("GET /api/v1/admin/users", "user "+user).Gate
	if g.Allowed || !strings.Contains(g.Needs, "admin") || slices.Contains(g.Holds, "admin") {
		t.Errorf("a user: %+v", g)
	}
	own := find("PUT /api/v1/admin/users/{id}/active", "user "+admin)
	if !own.Gate.Allowed || !slices.Contains(own.Gate.Holds, "admin") {
		t.Errorf("an admin: %+v", own.Gate)
	}
	if !slices.ContainsFunc(own.Steps, func(s tracing.Step) bool {
		return s.Kind == "voter" && !s.Granted && s.Reason != "" && s.Record != ""
	}) {
		t.Errorf("no voter says why not: %+v", own.Steps)
	}
}
