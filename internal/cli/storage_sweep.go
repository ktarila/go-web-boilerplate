package cli

import (
	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
)

func storageSweepCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "storage:sweep",
		Short: "Remove uploads never used, and files nothing refers to, after a day",
		Long:  "Housekeeping does this every night.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return a.with(cmd.Context(), func(p *app.App) error {
				n, err := p.Files.Sweep(cmd.Context(), a.Actor())
				if err == nil {
					a.Success("Removed %d files", n)
				}
				return err
			})
		},
	}
}
