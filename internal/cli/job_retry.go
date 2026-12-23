package cli

import (
	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
)

func jobRetryCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "job:retry ID",
		Short: "Run a failed job again",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.with(cmd.Context(), func(p *app.App) error {
				err := p.Jobs.Retry(cmd.Context(), a.Actor(), args[0])
				if err == nil {
					a.Success("Queued; the server will run it")
				}
				return err
			})
		},
	}
}
