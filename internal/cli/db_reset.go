package cli

import (
	"net/url"

	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/db"
)

func dbResetCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "db:reset",
		Short: "Delete everything and start again (not in production)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := a.Config()
			if err != nil {
				return err
			}
			if err := refuseInProduction(cfg, "db:reset"); err != nil {
				return err
			}
			// Says which database, without the password in its URL.
			where := "the database"
			if u, err := url.Parse(cfg.DatabaseURL); err == nil {
				where = u.Host + u.Path
			}
			if err := a.Confirm("Delete everything in " + where + "?"); err != nil {
				return err
			}
			if err := db.Reset(cmd.Context(), cfg.DatabaseURL); err != nil {
				return err
			}
			a.Success("Emptied and rebuilt %s", where)
			return nil
		},
	}
}
