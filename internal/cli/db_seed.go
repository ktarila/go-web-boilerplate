package cli

import (
	"context"
	"errors"

	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/tickets"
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

// sampleTickets are opened by the member; an agent answers the first.
var sampleTickets = []tickets.NewTicket{
	{
		Title:    "I cannot download last month's report",
		Body:     "The page says the file has expired. Can you send it again, please?",
		Priority: "high",
	},
	{
		Title:    "Change the name on my account",
		Body:     "My surname changed this month. Please update it to Adeyemi-Cole.",
		Priority: "normal",
	},
	{
		Title:    "Dark mode on the public site",
		Body:     "It would be easier to read in the evening. No rush at all.",
		Priority: "low",
	},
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

// seedTickets opens the sample tickets, unless there are some already.
func seedTickets(ctx context.Context, actor domain.Actor, p *app.App) error {
	if page, err := p.Tickets.List(ctx, actor, tickets.Search{}); err != nil || page.Total > 0 {
		return err
	}
	as := func(email string) (domain.Actor, error) {
		u, err := p.Users.FindByEmail(ctx, actor, email)
		if err != nil {
			return domain.Actor{}, err
		}
		return p.Users.ActorFor(ctx, u.ID)
	}
	member, err := as("member@example.com")
	if err != nil {
		return err
	}
	agent, err := as("agent@example.com")
	if err != nil {
		return err
	}
	for i, in := range sampleTickets {
		t, err := p.Tickets.Open(ctx, member, in)
		if err != nil {
			return err
		}
		if i == 0 {
			if _, err := p.Tickets.Assign(ctx, agent, t.ID, agent.UserID); err != nil {
				return err
			}
			if _, err := p.Tickets.Reply(
				ctx,
				agent,
				t.ID,
				"I have asked for a new copy. You will get an email with the link today.",
			); err != nil {
				return err
			}
		}
	}
	return nil
}
