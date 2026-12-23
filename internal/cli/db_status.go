package cli

import (
	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/db"
)

func dbStatusCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "db:status",
		Short: "List migrations and whether each is applied",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := a.Config()
			if err != nil {
				return err
			}
			all, err := db.Status(cmd.Context(), cfg.DatabaseURL)
			if err != nil {
				return err
			}
			if a.json {
				return a.JSON(all)
			}
			rows := [][]string{}
			for _, m := range all {
				state := "pending"
				if m.AppliedAt != nil {
					state = "applied " + m.AppliedAt.Local().Format("2 Jan 2006 15:04")
				}
				rows = append(rows, []string{m.File, state})
			}
			a.Table([]string{"migration", "state"}, rows)
			return nil
		},
	}
}
