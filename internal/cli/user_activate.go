package cli

import (
	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
	"github.com/ktarila/go-web-boilerplate/internal/users"
)

func userActivateCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "user:activate EMAIL",
		Short: "Let a user sign in again",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.withUser(cmd, args[0], func(p *app.App, u users.User) error {
				if _, err := p.Users.SetActive(cmd.Context(), a.Actor(), u.ID, true); err != nil {
					return err
				}
				a.Success("%s can sign in", u.Name)
				return nil
			})
		},
	}
}
