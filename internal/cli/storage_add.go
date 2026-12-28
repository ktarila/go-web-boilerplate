package cli

import (
	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
)

func storageAddCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "storage:add FOLDER",
		Short: "Put the files that storage:save copied back in the bucket",
		Long:  "Replaces a file with the same name, and leaves the others alone. make restore uses this.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.with(cmd.Context(), func(p *app.App) error {
				n, err := p.Files.AddFrom(cmd.Context(), args[0])
				if err == nil {
					a.Success("Added %d files", n)
				}
				return err
			})
		},
	}
}
