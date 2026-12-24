package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
	"github.com/ktarila/go-web-boilerplate/internal/users"
)

func userResetPasswordCmd(a *App) *cobra.Command {
	var show bool
	c := &cobra.Command{
		Use:   "user:reset-password EMAIL",
		Short: "Email a user a link to set their password",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.withUser(cmd, args[0], func(p *app.App, u users.User) error {
				if show {
					url, err := p.Users.PasswordLinkFor(cmd.Context(), a.Actor(), u.ID)
					if err != nil {
						return err
					}
					if a.json {
						return a.JSON(map[string]string{"link": url})
					}
					fmt.Fprintf(
						a.Out,
						"Give this to %s. It works once, within the next hour:\n%s\n",
						u.Name,
						url,
					)
					return nil
				}
				if err := p.Users.SendPasswordLink(cmd.Context(), a.Actor(), u.ID); err != nil {
					return err
				}
				a.Success("A link is on its way to %s, once the server is running", u.Email)
				return nil
			})
		},
	}
	c.Flags().BoolVar(&show, "show", false, "show the link instead, for when email is not working")
	return c
}
