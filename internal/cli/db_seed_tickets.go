package cli

import (
	"context"

	"github.com/ktarila/go-web-boilerplate/internal/app"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/tickets"
)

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
