package cli

import (
	"errors"

	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/users"
)

func userCreateAdminCmd(a *App) *cobra.Command {
	var email, name string
	c := &cobra.Command{
		Use:     "user:create-admin --email ADDRESS [--name NAME]",
		Short:   "Make an admin: a new account asks for a password, an existing one is given the role",
		Example: "  app user:create-admin --email ada@example.com --name \"Ada Obi\"",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return a.makeUser(cmd, email, name, []domain.Role{domain.RoleAdmin}, true)
		},
	}
	c.Flags().StringVar(&email, "email", "", "their email address")
	c.Flags().StringVar(&name, "name", "", "their full name")
	_ = c.MarkFlagRequired("email")
	return c
}

func userCreateCmd(a *App) *cobra.Command {
	var email, name string
	var roles []string
	c := &cobra.Command{
		Use:   "user:create --email ADDRESS [--name NAME] [--role ROLE]",
		Short: "Make an account, or give one more roles, and email them how to sign in",
		Long: "Make an account, or give an existing one more roles. Roles: " +
			roleNames(domain.Roles) + ".",
		Example: "  app user:create --email musa@example.com --name \"Musa Ali\" --role agent",
		RunE: func(cmd *cobra.Command, _ []string) error {
			var to []domain.Role
			for _, r := range roles {
				role, err := parseRole(r)
				if err != nil {
					return err
				}
				to = append(to, role)
			}
			return a.makeUser(cmd, email, name, to, false)
		},
	}
	c.Flags().StringVar(&email, "email", "", "their email address")
	c.Flags().StringVar(&name, "name", "", "their full name")
	c.Flags().StringSliceVar(&roles, "role", nil, "a role; repeat it, or separate with commas")
	_ = c.MarkFlagRequired("email")
	return c
}

// makeUser makes the account, or gives an existing one the roles. A new
// account asks for a password, or else is emailed how to set one.
func (a *App) makeUser(
	cmd *cobra.Command,
	email, name string,
	roles []domain.Role,
	askPassword bool,
) error {
	ctx := cmd.Context()
	return a.with(ctx, func(p *app.App) error {
		u, err := p.Users.FindByEmail(ctx, a.Actor(), email)
		var nobody *domain.RuleError
		if err != nil && !errors.As(err, &nobody) {
			return err
		}
		if err == nil {
			if len(roles) == 0 {
				a.Success("%s already has an account", u.Email)
				return nil
			}
			if u, err = p.Users.SetRoles(ctx, a.Actor(), u.ID, append(u.Roles, roles...)); err != nil {
				return err
			}
			a.Success("%s now has: %s", u.Email, roleNames(u.Roles))
			return nil
		}
		in := users.Account{Email: email, Name: name, Roles: roles}
		if in.Name == "" {
			if in.Name, err = a.Ask("Name"); err != nil {
				return err
			}
		}
		if askPassword {
			if in.Password, err = a.AskPassword(); err != nil {
				return err
			}
			if in.Password == "" { // or it would be taken for an invitation
				return errors.New("a password is needed")
			}
		}
		if _, err := p.Users.Add(ctx, a.Actor(), in); err != nil {
			return err
		}
		a.Success("%s has an account", in.Email)
		return nil
	})
}
