package cli

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/db"
	"github.com/ktarila/go-web-boilerplate/internal/app"
	"github.com/ktarila/go-web-boilerplate/internal/config"
	"github.com/ktarila/go-web-boilerplate/internal/server"
	"github.com/ktarila/go-web-boilerplate/internal/server/core"
	"github.com/ktarila/go-web-boilerplate/internal/tracing"
)

func serveCmd(a *App) *cobra.Command {
	var migrate, worker bool
	c := &cobra.Command{
		Use:   "serve",
		Short: "Run the web server, and the worker with it",
		Long: "Run the web server. It also does the background jobs and sends the emails,\n" +
			"which is all a small site needs. For a busy one, run serve --worker=false,\n" +
			"and as many app worker as it takes.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return a.serve(cmd.Context(), migrate, worker)
		},
	}
	c.Flags().BoolVar(&migrate, "migrate", false, "apply pending migrations first")
	c.Flags().BoolVar(&worker, "worker", true, "also do the background jobs and send the emails")
	return c
}

// logs writes to stderr: text for a person in development, JSON for a machine in
// production. It writes to the monitoring service too, if one is configured. Call
// stop after everything that may still log.
func (a *App) logs(
	ctx context.Context,
	cfg *config.Config,
) (logs slog.Handler, stop func(), err error) {
	opts := &slog.HandlerOptions{}
	if a.verbose {
		opts.Level = slog.LevelDebug
	}
	var h slog.Handler = slog.NewTextHandler(a.Err, opts)
	if cfg.IsProd() {
		h = slog.NewJSONHandler(a.Err, opts)
	}
	h, flush, err := a.shipLogs(ctx, h, cfg)
	if err != nil {
		return nil, nil, err
	}
	return h, func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if err := flush(ctx); err != nil {
			fmt.Fprintln(a.Err, "some logs were not sent:", err)
		}
	}, nil
}

func (a *App) serve(ctx context.Context, migrate, worker bool) error {
	cfg, err := a.Config()
	if err != nil {
		return err
	}
	logs, stopLogs, err := a.logs(ctx, cfg)
	if err != nil {
		return err
	}
	defer stopLogs()
	var recent *tracing.Recent
	if !cfg.IsProd() {
		recent = &tracing.Recent{} // for the Dev toolbar
		logs = slog.NewMultiHandler(logs, recent.Logs())
	}
	stopTraces, err := a.startTraces(ctx, cfg, recent, 5*time.Second)
	if err != nil {
		return err
	}
	defer stopTraces()
	logger := slog.New(logs)

	if migrate {
		applied, err := db.Migrate(ctx, cfg.DatabaseURL)
		if err != nil {
			return err
		}
		logger.Info("migrations applied", "count", len(applied))
	}
	modules, err := app.Open(ctx, cfg, logger)
	if err != nil {
		return err
	}
	defer modules.Close()
	if recent != nil {
		columns, err := modules.DB.AuditedColumns(ctx)
		if err != nil {
			return fmt.Errorf("ask which columns are private: %w", err)
		}
		tracing.HideColumns(columns)
	}
	stopMetrics, err := modules.SendMetrics(ctx, a.Version, logger)
	if err != nil {
		return err
	}
	defer stopMetrics()
	handler, err := server.New(core.Base{
		App:     modules,
		Logger:  logger,
		Version: a.Version,
		Traces:  recent,
	})
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
		ErrorLog:          slog.NewLogLogger(logs, slog.LevelError),
	}
	srv.RegisterOnShutdown(modules.Live.Close) // or the open streams would hold it up

	background := make(chan struct{})
	go func() {
		defer close(background)
		var wg sync.WaitGroup
		wg.Go(func() { modules.Listen(ctx) })
		if worker {
			wg.Go(func() { modules.Work(ctx) })
		}
		wg.Wait()
	}()
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	logger.Info(
		"listening",
		"addr", cfg.Addr,
		"env", cfg.Env,
		"worker", worker,
		"version", a.Version,
	)

	select {
	case err := <-failed:
		return fmt.Errorf("web server: %w", err)
	case <-ctx.Done():
	}
	logger.Info("stopping")
	stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 20*time.Second)
	defer cancel()
	if err := srv.Shutdown(stopCtx); err != nil {
		return errors.Join(fmt.Errorf("some requests did not finish: %w", err), srv.Close())
	}
	select {
	case <-background:
	case <-stopCtx.Done():
		logger.Warn("stopped in the middle of a job; it will run again")
	}
	return nil
}
