package cli

import (
	"encoding/json"

	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
)

func settingResetCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "setting:reset KEY",
		Short: "Put a setting back to its default",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.with(cmd.Context(), func(p *app.App) error {
				err := p.Settings.Save(cmd.Context(), a.Actor(), map[string]json.RawMessage{
					args[0]: json.RawMessage("null"),
				})
				if err == nil {
					a.Success("%s is back to its default", args[0])
				}
				return err
			})
		},
	}
}
