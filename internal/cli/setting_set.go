package cli

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
	"github.com/ktarila/go-web-boilerplate/internal/settings"
)

func settingSetCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:     "setting:set KEY VALUE",
		Short:   "Change a setting",
		Example: "  app setting:set tickets.close_after_days 14",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			key, value := args[0], args[1]
			return a.with(cmd.Context(), func(p *app.App) error {
				all, err := p.Settings.List(cmd.Context(), a.Actor())
				if err != nil {
					return err
				}
				raw := json.RawMessage(value)
				for _, s := range all {
					if s.Key == key && (s.Kind == settings.KindText || s.Kind == settings.KindEmail) {
						raw, _ = json.Marshal(value)
					}
				}
				if !json.Valid(raw) {
					return fmt.Errorf("%q is not a value %s can have", value, key)
				}
				if err := p.Settings.Save(cmd.Context(), a.Actor(), map[string]json.RawMessage{key: raw}); err != nil {
					return err
				}
				a.Success("%s is now %s", key, value)
				return nil
			})
		},
	}
}
