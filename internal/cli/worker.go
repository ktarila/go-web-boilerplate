package cli

import (
	"log/slog"
	"time"

	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
)

func workerCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "worker",
		Short: "Do the background jobs and send the emails, until stopped",
		Long: "Do the background jobs and send the emails, as messenger:consume does.\n" +
			"Run as many as you like: Postgres gives each job to one of them.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := a.Config()
			if err != nil {
				return err
			}
			logs, stopLogs, err := a.logs(cmd.Context(), cfg)
			if err != nil {
				return err
			}
			defer stopLogs()
			stopTraces, err := a.startTraces(cmd.Context(), cfg, nil, 5*time.Second)
			if err != nil {
				return err
			}
			defer stopTraces()
			logger := slog.New(logs)
			modules, err := app.Open(cmd.Context(), cfg, logger)
			if err != nil {
				return err
			}
			defer modules.Close()
			stopMetrics, err := modules.SendMetrics(cmd.Context(), a.Version, logger)
			if err != nil {
				return err
			}
			defer stopMetrics()
			logger.Info("working")
			modules.Work(cmd.Context())
			logger.Info("stopped")
			return nil
		},
	}
}
