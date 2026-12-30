package server

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	sdk "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/metrics"
	"github.com/ktarila/go-web-boilerplate/internal/server/core"
)

// Through the real server, so that a middleware which copies the request, and so
// loses its route, fails here.
func TestRequestsAreMeasuredByRoute(t *testing.T) {
	a, b := start(t)
	a.User("admin@example.com", domain.RoleAdmin)
	b.signIn("admin@example.com")
	logger, reader := slog.New(slog.DiscardHandler), sdk.NewManualReader()
	m, err := metrics.New(t.Context(), reader, "test", logger)
	if err != nil {
		t.Fatal(err)
	}
	a.Measure(m)
	h, err := New(core.Base{App: a.App, Logger: logger})
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		path := "/api/v1/admin/users/" + domain.NewID()
		r := httptest.NewRequestWithContext(t.Context(), "GET", path, nil)
		r.Header.Set("Authorization", "Bearer "+b.token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != http.StatusNotFound {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
	}

	var all metricdata.ResourceMetrics
	if err := reader.Collect(t.Context(), &all); err != nil {
		t.Fatal(err)
	}
	found := map[string]metricdata.Aggregation{}
	for _, scope := range all.ScopeMetrics {
		for _, one := range scope.Metrics {
			found[one.Name] = one.Data
		}
	}
	requests, _ := found["http.server.request.duration"].(metricdata.Histogram[float64])
	if len(requests.DataPoints) != 1 || requests.DataPoints[0].Count != 2 {
		t.Fatalf("two users should be one route: %+v", requests.DataPoints)
	}
	route, _ := requests.DataPoints[0].Attributes.Value("http.route")
	if route.AsString() != "/api/v1/admin/users/{id}" {
		t.Errorf("the route is %q", route.AsString())
	}
	queues, _ := found["app.queue.due"].(metricdata.Gauge[int64])
	if len(queues.DataPoints) != 2 {
		t.Errorf("queues: %+v", queues.DataPoints)
	}
	if found["db.client.operation.duration"] == nil {
		t.Error("no queries")
	}
}
