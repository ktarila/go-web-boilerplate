package cli

import (
	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
)

func jobRunCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:     "job:run [KIND]",
		Short:   "Do the jobs that are waiting, or start a nightly one now",
		Long:    "Without a kind, does every job that is waiting, then stops.\nWith one, queues that nightly job first.",
		Example: "  app job:run housekeeping",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			return a.with(ctx, func(p *app.App) error {
				if len(args) == 1 {
					if _, err := p.Jobs.Start(ctx, a.Actor(), args[0]); err != nil {
						return err
					}
				}
				n := 0
				for ctx.Err() == nil {
					ran, err := p.Jobs.RunOnce(ctx)
					if err != nil {
						return err
					}
					if !ran {
						break
					}
					n++
				}
				a.Success("Ran %d; see how they went with job:list", n)
				return ctx.Err()
			})
		},
	}
}
