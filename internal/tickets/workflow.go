package tickets

import (
	"context"

	"github.com/ktarila/go-web-boilerplate/internal/authz"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/store"
	"github.com/ktarila/go-web-boilerplate/internal/workflow"
)

// Where a ticket can be.
const (
	Opened   workflow.Place = "open"
	Answered workflow.Place = "answered"
	Closed   workflow.Place = "closed"
)

// Flow is a ticket's workflow. To see it drawn: app workflow:dump ticket.
func Flow() *workflow.Workflow[store.Ticket] {
	w := workflow.New[store.Ticket](
		"ticket",
		Opened,
		[]workflow.Place{Opened, Answered, Closed},
		workflow.Transition{
			Name:    "answer",
			Label:   "Answer",
			From:    []workflow.Place{Opened},
			To:      Answered,
			Implied: true,
		}, // by replying
		workflow.Transition{
			Name:  "reopen",
			Label: "Reopen",
			From:  []workflow.Place{Answered, Closed},
			To:    Opened,
		},
		workflow.Transition{
			Name:  "close",
			Label: "Close",
			From:  []workflow.Place{Opened, Answered},
			To:    Closed,
		},
	)
	// A guard asks the voter, so a rule is written once.
	ask := func(action authz.Action) workflow.Guard[store.Ticket] {
		return func(ctx context.Context, actor domain.Actor, ticket store.Ticket) error {
			return may.Check(ctx, actor, action, ticket)
		}
	}
	w.Guard("answer", ask(Respond))
	w.Guard("reopen", ask(Reopen))
	w.Guard("close", ask(Close))
	return w
}

func place(row store.Ticket) workflow.Place { return workflow.Place(row.Place) }

// move makes a transition on a locked ticket, and saves where it went.
func (t *Tickets) move(
	ctx context.Context,
	q *store.Queries,
	actor domain.Actor,
	row store.Ticket,
	transition, reason string,
) error {
	_, err := t.flow.Apply(
		ctx,
		q,
		actor,
		row.ID,
		place(row),
		transition,
		reason,
		row,
		func(to workflow.Place) error {
			return q.SetTicketPlace(ctx, store.SetTicketPlaceParams{ID: row.ID, Place: string(to)})
		},
	)
	return err
}
