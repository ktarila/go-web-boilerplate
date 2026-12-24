package cli

import (
	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
	"github.com/ktarila/go-web-boilerplate/internal/users"
)

func userShowCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "user:show EMAIL",
		Short: "Show one user",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.withUser(cmd, args[0], func(_ *app.App, u users.User) error {
				if a.json {
					return a.JSON(u)
				}
				yes := func(b bool) string {
					if b {
						return "yes"
					}
					return "no"
				}
				a.Table([]string{"", ""}, [][]string{
					{"Name", u.Name},
					{"Email", u.Email},
					{"Roles", roleNames(u.Roles)},
					{"State", activeWord(u.Active)},
					{"Has a password", yes(u.HasPassword)},
					{"Last signed in", when(u.LastSignInAt)},
				})
				return nil
			})
		},
	}
}

// withUser runs a command about the user with that email address.
func (a *App) withUser(
	cmd *cobra.Command,
	email string,
	do func(*app.App, users.User) error,
) error {
	return a.with(cmd.Context(), func(p *app.App) error {
		u, err := p.Users.FindByEmail(cmd.Context(), a.Actor(), email)
		if err != nil {
			return err
		}
		return do(p, u)
	})
}
