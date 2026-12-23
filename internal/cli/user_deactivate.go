package cli

import (
	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
	"github.com/ktarila/go-web-boilerplate/internal/users"
)

func userDeactivateCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "user:deactivate EMAIL",
		Short: "Stop a user signing in, at once",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.withUser(cmd, args[0], func(p *app.App, u users.User) error {
				if _, err := p.Users.SetActive(cmd.Context(), a.Actor(), u.ID, false); err != nil {
					return err
				}
				a.Success("%s can no longer sign in", u.Name)
				return nil
			})
		},
	}
}
