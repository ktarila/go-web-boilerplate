package cli

import (
	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/db"
)

func dbRollbackCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "db:rollback",
		Short: "Undo the last migration",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := a.Config()
			if err != nil {
				return err
			}
			if err := a.Confirm("Undo the last migration? Data in anything it removes is lost."); err != nil {
				return err
			}
			m, err := db.Rollback(cmd.Context(), cfg.DatabaseURL)
			if err != nil {
				return err
			}
			if a.json {
				return a.JSON(m)
			}
			a.Success("Undid %s", m.File)
			return nil
		},
	}
}
