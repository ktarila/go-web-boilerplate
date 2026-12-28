package cli

import (
	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
)

func storageSaveCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "storage:save FOLDER",
		Short: "Copy every file in the bucket into a folder",
		Long:  "make backup uses this, and storage:add puts the files back.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.with(cmd.Context(), func(p *app.App) error {
				n, err := p.Files.SaveTo(cmd.Context(), args[0])
				if err == nil {
					a.Success("Saved %d files", n)
				}
				return err
			})
		},
	}
}
