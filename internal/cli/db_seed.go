package cli

import (
	"errors"

	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/users"
)

const samplePassword = "sample-password"

// sample is one person for each role: the fixtures.
var sample = []users.Account{
	{Email: "admin@example.com", Name: "Amina Yusuf", Roles: []domain.Role{domain.RoleAdmin}},
	{Email: "editor@example.com", Name: "Chidi Okafor", Roles: []domain.Role{domain.RoleEditor}},
	{Email: "agent@example.com", Name: "Halima Garba", Roles: []domain.Role{domain.RoleAgent}},
	{Email: "member@example.com", Name: "Tunde Adeyemi", Roles: []domain.Role{domain.RoleMember}},
}

func dbSeedCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "db:seed",
		Short: "Fill the database with sample data (not in production)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := a.Config()
			if err != nil {
				return err
			}
			if err := refuseInProduction(cfg, "db:seed"); err != nil {
				return err
			}
			return a.with(cmd.Context(), func(p *app.App) error {
				rows := [][]string{}
				for _, u := range sample {
					u.Password = samplePassword
					var there domain.FieldErrors
					// Already there is fine: the command can be repeated.
					if _, err := p.Users.Add(cmd.Context(), a.Actor(), u); err != nil && !errors.As(err, &there) {
						return err
					}
					rows = append(rows, []string{u.Name, u.Email, roleNames(u.Roles)})
				}
				if err := seedTickets(cmd.Context(), a.Actor(), p); err != nil {
					return err
				}
				if _, err := p.CMS.Seed(cmd.Context(), a.Actor()); err != nil {
					return err
				}
				a.Success("Sample users, all with the password %q:", samplePassword)
				if !a.json {
					a.Table([]string{"name", "email", "roles"}, rows)
				}
				return nil
			})
		},
	}
}
