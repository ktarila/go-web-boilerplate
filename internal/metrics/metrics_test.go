package metrics

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/postgres"
)

// A service of our own, to see what is sent, and how. A name is sent as it is
// written, so it can be looked for in the body.
func TestTheMetricsAreSent(t *testing.T) {
	type sent struct{ path, auth, body string }
	got := make(chan sent, 10)
	service := httptest.NewServer(
		http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			got <- sent{r.URL.Path, r.Header.Get("Authorization"), string(body)}
		}),
	)
	defer service.Close()
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", service.URL+"/otlp")
	t.Setenv("OTEL_EXPORTER_OTLP_HEADERS", "Authorization=Basic MTIzOmtleQ==")
	t.Setenv("OTEL_SERVICE_NAME", "shop")

	m, err := Start(t.Context(), "v1.2.3", slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	m.Request("/x/{id}", "GET", 200, time.Second)
	m.Query("GetUser", time.Millisecond, false)
	m.Query("", time.Millisecond, true)
	m.Job("export", "failed", time.Second)
	m.Email(false)
	m.Pool(func() postgres.Stats { return postgres.Stats{InUse: 3, Max: 20} })
	m.Gauge("app.live.streams", "Streams.", func() int { return 6 })
	m.Queues(map[string]Due{
		"emails": func(context.Context) (int64, time.Duration, error) {
			return 7, time.Minute, nil
		},
		"broken": func(context.Context) (int64, time.Duration, error) {
			return 0, 0, errors.New("the database is down")
		},
	})
	if err := m.Stop(t.Context()); err != nil { // which sends them
		t.Fatal(err)
	}

	s := <-got
	if s.path != "/otlp/v1/metrics" || s.auth != "Basic MTIzOmtleQ==" {
		t.Errorf("sent to %s as %q", s.path, s.auth)
	}
	for _, want := range []string{
		"shop", "v1.2.3",
		"http.server.request.duration", "/x/{id}",
		"db.client.operation.duration", "GetUser", "other", "error.type",
		"app.job.duration", "export", "failed",
		"app.emails", "refused",
		"app.db.connections.in_use", "app.db.connections.max", "app.db.connections.wait",
		"app.live.streams",
		"app.queue.due", "app.queue.oldest_due",
	} {
		if !strings.Contains(s.body, want) {
			t.Errorf("no %s", want)
		}
	}
	if strings.Contains(s.body, "broken") {
		t.Error("a queue nobody could read has a number")
	}
}
