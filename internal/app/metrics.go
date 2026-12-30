package app

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/metrics"
)

// SendMetrics has the shared modules report to the monitoring service, if one is
// configured. Call it before the work starts, and stop when it is over. A feature
// needs nothing here.
func (a *App) SendMetrics(
	ctx context.Context,
	version string,
	logger *slog.Logger,
) (stop func(), err error) {
	if !a.Config.SendTelemetry {
		return func() {}, nil
	}
	m, err := metrics.Start(ctx, version, logger)
	if err != nil {
		return nil, fmt.Errorf("metrics (OTEL_…): %w", err)
	}
	a.Measure(m)
	logger.Info("sending metrics")
	return func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if err := m.Stop(ctx); err != nil {
			logger.Warn("the last metrics were not sent", "error", err)
		}
	}, nil
}

// Measure connects the shared modules to m. They do not know what becomes of the
// numbers.
func (a *App) Measure(m *metrics.Metrics) {
	a.Metrics = m
	a.DB.OnQuery(m.Query)
	a.Jobs.OnDone(m.Job)
	a.Mail.OnSend(m.Email)
	m.Pool(a.DB.Stats)
	m.Queues(map[string]metrics.Due{"jobs": a.Jobs.Due, "emails": a.Mail.Due})
	m.Gauge("app.live.streams", "Open pages listening for live updates.", a.Live.Count)
}
