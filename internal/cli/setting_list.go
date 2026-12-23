package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
)

func settingListCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "setting:list",
		Short: "List every setting",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return a.with(cmd.Context(), func(p *app.App) error {
				all, err := p.Settings.List(cmd.Context(), a.Actor())
				if err != nil {
					return err
				}
				if a.json {
					return a.JSON(all)
				}
				rows := [][]string{}
				for _, s := range all {
					note := ""
					if s.Changed {
						note = fmt.Sprintf("changed from %v", s.Default)
					}
					rows = append(rows, []string{s.Key, fmt.Sprint(s.Value), note})
				}
				a.Table([]string{"setting", "value", ""}, rows)
				return nil
			})
		},
	}
}
