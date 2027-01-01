package cli

import (
	"context"
	"fmt"
	"log/slog"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	sdklog "go.opentelemetry.io/otel/sdk/log"

	"github.com/ktarila/go-web-boilerplate/internal/config"
	"github.com/ktarila/go-web-boilerplate/internal/metrics"
)

// shipLogs also sends what local logs to the monitoring service the metrics go
// to, if one is configured. Call the returned function last, to send what is
// still waiting.
func (a *App) shipLogs(
	ctx context.Context,
	local slog.Handler,
	cfg *config.Config,
) (slog.Handler, func(context.Context) error, error) {
	// A failed send, of the metrics and the traces too, is reported here only: sending the
	// report would fail the same way, over and over.
	otel.SetErrorHandler(
		otel.ErrorHandlerFunc(func(err error) {
			slog.New(local).Warn("logs, metrics or traces not sent", "error", err)
		}),
	)
	if !cfg.SendTelemetry {
		return local, func(context.Context) error { return nil }, nil
	}
	about, err := metrics.About(ctx, a.Version)
	if err != nil {
		return nil, nil, fmt.Errorf("sending logs: %w", err)
	}
	exporter, err := otlploghttp.New(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("sending logs: %w", err)
	}
	provider := sdklog.NewLoggerProvider(
		sdklog.WithProcessor(sdklog.NewBatchProcessor(exporter)),
		sdklog.WithResource(about),
	)
	remote := leveled{
		Handler: otelslog.NewHandler("app", otelslog.WithLoggerProvider(provider)),
		level:   slog.LevelInfo,
	}
	if a.verbose {
		remote.level = slog.LevelDebug
	}
	return slog.NewMultiHandler(local, remote), provider.Shutdown, nil
}

// leveled drops what is below its level. The OpenTelemetry handler has no level
// of its own, and would send every debug line.
type leveled struct {
	slog.Handler
	level slog.Level
}

func (h leveled) Enabled(ctx context.Context, l slog.Level) bool {
	return l >= h.level && h.Handler.Enabled(ctx, l)
}

func (h leveled) WithAttrs(attrs []slog.Attr) slog.Handler {
	return leveled{Handler: h.Handler.WithAttrs(attrs), level: h.level}
}

func (h leveled) WithGroup(name string) slog.Handler {
	return leveled{Handler: h.Handler.WithGroup(name), level: h.level}
}
