package cli

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/config"
)

// Not in logs_test.go, which Go would take for a test.
func logsTestCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "logs:test",
		Short: "Send a test line to the monitoring service the logs go to",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := a.Config()
			if err != nil {
				return err
			}
			if err := a.sendTestLog(cmd.Context(), cfg); err != nil {
				return err
			}
			a.Success(`The service took it. Look there for the line "logs:test"`)
			return nil
		},
	}
}

// sendTestLog sends one line the way the server does, and
// waits, so that a wrong address or token is answered here.
func (a *App) sendTestLog(ctx context.Context, cfg *config.Config) error {
	nowhere := slog.DiscardHandler
	h, flush, err := a.shipLogs(ctx, nowhere, cfg)
	if err != nil {
		return err
	}
	if h == nowhere {
		return errors.New("logs are not sent anywhere: OTEL_EXPORTER_OTLP_ENDPOINT is not set")
	}
	slog.New(h).InfoContext(ctx, "logs:test")
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if err := flush(ctx); err != nil {
		return fmt.Errorf("the line was not sent: %w", err)
	}
	return nil
}
