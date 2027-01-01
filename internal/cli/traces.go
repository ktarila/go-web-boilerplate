package cli

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/spf13/cobra"
	"go.opentelemetry.io/otel"

	"github.com/ktarila/go-web-boilerplate/internal/config"
	"github.com/ktarila/go-web-boilerplate/internal/metrics"
	"github.com/ktarila/go-web-boilerplate/internal/tracing"
)

// startTraces records the steps of requests, jobs and commands from now on. It keeps them in
// recent, unless that is nil, and sends them if the configuration says where. Call stop when
// the work is over. It sends what is still waiting, and gives up after patience.
func (a *App) startTraces(
	ctx context.Context,
	cfg *config.Config,
	recent *tracing.Recent,
	patience time.Duration,
) (stop func(), err error) {
	if !cfg.SendTraces && recent == nil {
		return func() {}, nil
	}
	about, err := metrics.About(ctx, a.Version)
	if err != nil {
		return nil, fmt.Errorf("traces: %w", err)
	}
	flush, err := tracing.Start(ctx, about, recent, cfg.SendTraces)
	if err != nil {
		return nil, fmt.Errorf("traces: %w", err)
	}
	return func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), patience)
		defer cancel()
		if err := flush(ctx); err != nil {
			otel.Handle(err)
		}
	}, nil
}

// untraced are the commands that are not a trace: each request and job of the server and the
// worker is one, a container asks doctor every half minute, and the rest only write code.
var untraced = []string{
	"serve",
	"worker",
	"doctor",
	"version",
	"openapi:dump",
	"project:init",
	"feature:new",
	"import:new",
	"gotenberg:add",
	"social:add",
}

// traced makes a command's run one trace, with its steps.
func (a *App) traced(c *cobra.Command) {
	run := c.RunE
	if run == nil || slices.Contains(untraced, c.Name()) {
		return
	}
	c.RunE = func(cmd *cobra.Command, args []string) error {
		cfg, err := a.Config()
		if err != nil {
			return run(cmd, args) // which says so, if it needs any
		}
		// A command does its work all the same, so only --verbose says it was not sent.
		otel.SetErrorHandler(
			otel.ErrorHandlerFunc(func(err error) {
				if a.verbose {
					fmt.Fprintln(a.Err, "the trace was not sent:", err)
				}
			}),
		)
		var recent *tracing.Recent
		if a.trace {
			recent = &tracing.Recent{}
		}
		stop, err := a.startTraces(cmd.Context(), cfg, recent, 2*time.Second)
		if err != nil {
			return err
		}
		defer stop()
		ctx, done := tracing.Command(cmd.Context(), cmd.Name())
		cmd.SetContext(ctx)
		err = run(cmd, args)
		done(err)
		if recent != nil {
			for _, t := range recent.List() {
				t.Write(a.Err) // stdout is for what the command says, which may be JSON
			}
		}
		return err
	}
}
