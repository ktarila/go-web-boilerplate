package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/users"
)

func userAddRoleCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:     "user:add-role EMAIL ROLE",
		Short:   "Give a user a role",
		Long:    "Give a user a role: " + roleNames(domain.Roles) + ".",
		Example: "  app user:add-role ada@example.com agent",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			role, err := parseRole(args[1])
			if err != nil {
				return err
			}
			return a.withUser(cmd, args[0], func(p *app.App, u users.User) error {
				if _, err := p.Users.SetRoles(cmd.Context(), a.Actor(), u.ID, append(u.Roles, role)); err != nil {
					return err
				}
				a.Success("%s has the role %s", u.Name, role)
				return nil
			})
		},
	}
}

func parseRole(name string) (domain.Role, error) {
	r, ok := domain.ParseRole(name)
	if !ok {
		return "", fmt.Errorf(
			"there is no role called %q; there are: %s",
			name,
			roleNames(domain.Roles),
		)
	}
	return r, nil
}
