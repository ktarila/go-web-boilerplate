package cli

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/trace"

	"github.com/ktarila/go-web-boilerplate/internal/config"
)

func TestLogsAreSentOnlyWhenACollectorIsNamed(t *testing.T) {
	var path, auth, body string
	collector := httptest.NewServer(
		http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			path, auth, body = r.URL.Path, r.Header.Get("Authorization"), string(b)
		}),
	)
	defer collector.Close()

	log := func(send bool) string {
		var local strings.Builder
		a := &App{Version: "v-test"}
		h, shutdown, err := a.shipLogs(
			t.Context(),
			slog.NewTextHandler(&local, nil),
			&config.Config{Env: "prod", SendTelemetry: send},
		)
		if err != nil {
			t.Fatal(err)
		}
		slog.New(h).Info("page published")
		if err := shutdown(t.Context()); err != nil {
			t.Fatal(err)
		}
		return local.String()
	}

	if local := log(false); path != "" || !strings.Contains(local, "page published") {
		t.Errorf("with no collector: sent to %q, logged %q", path, local)
	}

	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", collector.URL+"/otlp")
	t.Setenv("OTEL_EXPORTER_OTLP_HEADERS", "Authorization=Basic dGVzdA==")
	local := log(true)
	if path != "/otlp/v1/logs" || auth != "Basic dGVzdA==" {
		t.Errorf("sent to %q with %q", path, auth)
	}
	for _, want := range []string{"page published", "v-test", "service.instance.id"} {
		if !strings.Contains(body, want) {
			t.Errorf("what was sent lacks %q", want)
		}
	}
	if !strings.Contains(local, "page published") {
		t.Errorf("not logged locally: %q", local)
	}
}

func TestDebugLinesAreSentOnlyWithVerbose(t *testing.T) {
	var body string
	collector := httptest.NewServer(
		http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			body = string(b)
		}),
	)
	defer collector.Close()
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", collector.URL)

	for _, verbose := range []bool{false, true} {
		body = ""
		a := &App{verbose: verbose}
		h, shutdown, err := a.shipLogs(t.Context(), slog.DiscardHandler, &config.Config{
			Env:           "prod",
			SendTelemetry: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		// With an attribute too: a logger made from this one keeps the level.
		logger := slog.New(h).With("module", "pages")
		logger.Debug("one query")
		logger.Info("one request")
		if err := shutdown(t.Context()); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(body, "one request") {
			t.Errorf("verbose %v: the info line was not sent", verbose)
		}
		if got := strings.Contains(body, "one query"); got != verbose {
			t.Errorf("verbose %v: debug line sent: %v", verbose, got)
		}
	}
}

func TestSendingATestLineSaysWhetherItArrived(t *testing.T) {
	status := http.StatusOK
	collector := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
		}),
	)
	defer collector.Close()
	cfg := &config.Config{Env: "prod"}
	send := func() error { return (&App{}).sendTestLog(t.Context(), cfg) }

	if err := send(); err == nil {
		t.Error("with no collector: no error")
	}
	cfg.SendTelemetry = true
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", collector.URL)
	if err := send(); err != nil {
		t.Errorf("taken: %v", err)
	}
	status = http.StatusUnauthorized
	if err := send(); err == nil || !strings.Contains(err.Error(), "401") {
		t.Errorf("refused: %v", err)
	}
}

func TestALineThatIsSentSaysWhichTraceItIsFrom(t *testing.T) {
	var body string
	collector := httptest.NewServer(
		http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			body = string(b)
		}),
	)
	defer collector.Close()
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", collector.URL)
	h, shutdown, err := (&App{}).shipLogs(
		t.Context(),
		slog.DiscardHandler,
		&config.Config{Env: "prod", SendTelemetry: true},
	)
	if err != nil {
		t.Fatal(err)
	}
	id := trace.TraceID([]byte("sixteen letters!"))
	ctx := trace.ContextWithSpanContext(
		t.Context(),
		trace.NewSpanContext(trace.SpanContextConfig{TraceID: id, SpanID: trace.SpanID{1}}),
	)
	slog.New(h).WarnContext(ctx, "a used cookie")
	if err := shutdown(t.Context()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, "a used cookie") || !strings.Contains(body, string(id[:])) {
		t.Errorf("sent %q", body)
	}
}
