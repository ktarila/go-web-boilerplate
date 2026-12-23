package cli

import (
	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
)

func storageCheckCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "storage:check",
		Short: "Save, read back and remove a small file in the bucket",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return a.with(cmd.Context(), func(p *app.App) error {
				if err := p.Files.Check(cmd.Context()); err != nil {
					return err
				}
				a.Success("The bucket saved a file, read it back and removed it")
				return nil
			})
		},
	}
}
