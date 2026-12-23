package cli

import (
	"slices"

	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/users"
)

func userRemoveRoleCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "user:remove-role EMAIL ROLE",
		Short: "Take a role away from a user",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			role, err := parseRole(args[1])
			if err != nil {
				return err
			}
			return a.withUser(cmd, args[0], func(p *app.App, u users.User) error {
				left := slices.DeleteFunc(u.Roles, func(r domain.Role) bool { return r == role })
				if _, err := p.Users.SetRoles(cmd.Context(), a.Actor(), u.ID, left); err != nil {
					return err
				}
				a.Success("%s does not have the role %s", u.Name, role)
				return nil
			})
		},
	}
}
