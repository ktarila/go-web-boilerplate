package cli

import (
	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/db"
)

func dbMigrateCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "db:migrate",
		Short: "Apply pending migrations",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := a.Config()
			if err != nil {
				return err
			}
			applied, err := db.Migrate(cmd.Context(), cfg.DatabaseURL)
			if err != nil {
				return err
			}
			if a.json {
				return a.JSON(applied)
			}
			for _, m := range applied {
				a.Success("Applied %s", m.File)
			}
			if len(applied) == 0 {
				a.Success("Nothing to apply; the database is up to date.")
			}
			return nil
		},
	}
}
