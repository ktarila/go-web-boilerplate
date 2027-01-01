package tickets

// The module's actions: what the web server and the command line ask of it.
// Each one validates, asks the voter, and saves, in that order.

import (
	"context"
	"fmt"
	"strings"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/jobs"
	"github.com/ktarila/go-web-boilerplate/internal/notify"
	"github.com/ktarila/go-web-boilerplate/internal/store"
	"github.com/ktarila/go-web-boilerplate/internal/validate"
)

// Open opens a ticket. The admins are told by a job, which is saved in the
// same transaction: there is never a ticket nobody hears of, nor news of a
// ticket that was not saved.
func (t *Tickets) Open(ctx context.Context, actor domain.Actor, in NewTicket) (Ticket, error) {
	if actor.UserID == "" || !actor.Is(domain.RoleUser) {
		return Ticket{}, domain.ErrForbidden
	}
	v := validate.New()
	v.Text("title", &in.Title, validate.Required, validate.Max(120))
	v.Text("body", &in.Body, validate.Required, validate.Min(10), validate.Max(5000))
	v.Text("priority", &in.Priority, validate.Required, validate.OneOf(Priorities...))
	if err := v.Err(); err != nil {
		return Ticket{}, err
	}

	id := domain.NewID()
	err := t.db.InTx(ctx, actor, func(q *store.Queries) error {
		if err := q.InsertTicket(ctx, store.InsertTicketParams{
			ID:       id,
			Title:    in.Title,
			Body:     in.Body,
			Priority: in.Priority,
			Place:    string(t.flow.Initial),
			AuthorID: actor.UserID,
		}); err != nil {
			return err
		}
		if err := t.flow.Start(ctx, q, id, ""); err != nil {
			return err
		}
		_, err := jobs.Enqueue(ctx, q, AnnounceJob, announcement{TicketID: id})
		return err
	})
	if err != nil {
		return Ticket{}, err
	}
	return t.Get(ctx, actor, id)
}

// List is a page of tickets: all of them for an admin, and a user's own.
func (t *Tickets) List(
	ctx context.Context,
	actor domain.Actor,
	in Search,
) (domain.Page[TicketSummary], error) {
	if !actor.Is(domain.RoleUser) {
		return domain.Page[TicketSummary]{}, domain.ErrForbidden
	}
	arg := store.ListTicketsParams{
		Place:    in.Place,
		Priority: in.Priority,
		Search:   strings.TrimSpace(in.Text),
		Sort:     in.Sort,
		Lim:      in.Limit(),
		Off:      in.Offset(),
	}
	if !actor.Is(domain.RoleAdmin) {
		arg.AuthorID = &actor.UserID
	}
	if in.Mine {
		arg.AssigneeID = &actor.UserID
	}
	var out []TicketSummary
	var total int64
	err := t.db.Read(ctx, func(q *store.Queries) error {
		rows, err := q.ListTickets(ctx, arg)
		for _, r := range rows {
			total = r.Total
			out = append(out, summary(r.Ticket, r.AuthorName, r.AssigneeName))
		}
		return err
	})
	return domain.NewPage(out, total, in.Paging), err
}

// Get is one ticket, with its replies.
func (t *Tickets) Get(ctx context.Context, actor domain.Actor, id string) (out Ticket, err error) {
	err = t.db.Read(ctx, func(q *store.Queries) error {
		r, err := q.GetTicket(ctx, id)
		if err != nil {
			return err
		}
		if err := may.Check(ctx, actor, View, r.Ticket); err != nil {
			return err
		}
		out = Ticket{
			TicketSummary: summary(r.Ticket, r.AuthorName, r.AssigneeName),
			Body:          r.Ticket.Body,
			Replies:       []Reply{},
			Can: TicketCan{
				Reply:  may.Can(ctx, actor, Respond, r.Ticket),
				Assign: may.Can(ctx, actor, Assign, r.Ticket),
			},
			Moves: t.flow.Options(ctx, actor, place(r.Ticket), r.Ticket),
		}
		replies, err := q.ListTicketReplies(ctx, id)
		for _, m := range replies {
			out.Replies = append(out.Replies, Reply{
				ID:        m.ID,
				AuthorID:  m.AuthorID,
				Author:    m.AuthorName,
				Body:      m.Body,
				CreatedAt: m.CreatedAt,
			})
		}
		return err
	})
	return out, err
}

// Reply adds a message. An admin's answers the ticket; its author's opens it again.
func (t *Tickets) Reply(ctx context.Context, actor domain.Actor, id, body string) (Ticket, error) {
	v := validate.New()
	v.Text("body", &body, validate.Required, validate.Max(5000))
	if err := v.Err(); err != nil {
		return Ticket{}, err
	}
	return t.change(ctx, actor, id, func(q *store.Queries, row store.Ticket) error {
		if err := may.Check(ctx, actor, Respond, row); err != nil {
			return err
		}
		if err := q.InsertTicketReply(ctx, store.InsertTicketReplyParams{
			ID:       domain.NewID(),
			TicketID: id,
			AuthorID: actor.UserID,
			Body:     body,
		}); err != nil {
			return err
		}
		own := row.AuthorID == actor.UserID
		move, tell := "answer", row.AuthorID
		if own {
			move, tell = "reopen", ""
			if row.AssigneeID != nil {
				tell = *row.AssigneeID
			}
		}
		if t.flow.Can(ctx, actor, place(row), move, row) == nil {
			if err := t.move(ctx, q, actor, row, move, ""); err != nil {
				return err
			}
		} else if err := q.SetTicketPlace(ctx, store.SetTicketPlaceParams{ID: id, Place: row.Place}); err != nil { // only its date
			return err
		}
		if tell == "" || tell == actor.UserID {
			return nil
		}
		return t.notify.Send(ctx, q, []string{tell}, notify.Message{
			Kind:  "ticket",
			Title: fmt.Sprintf("New reply on ticket #%d", row.Number),
			Body:  row.Title,
			Link:  link(id),
		})
	})
}

// Assign gives the ticket to an admin, or to nobody with "".
func (t *Tickets) Assign(
	ctx context.Context,
	actor domain.Actor,
	id, adminID string,
) (Ticket, error) {
	return t.change(ctx, actor, id, func(q *store.Queries, row store.Ticket) error {
		if err := may.Check(ctx, actor, Assign, row); err != nil {
			return err
		}
		if adminID == "" {
			return q.SetTicketAssignee(ctx, store.SetTicketAssigneeParams{ID: id})
		}
		if found, err := q.OptionAdmins(ctx, store.OptionAdminsParams{Picked: adminID, Lim: 1}); err != nil {
			return err
		} else if len(found) == 0 {
			return domain.FieldErrors{"assigneeId": "Choose an admin."}
		}
		if err := q.SetTicketAssignee(ctx, store.SetTicketAssigneeParams{ID: id, AssigneeID: &adminID}); err != nil {
			return err
		}
		if adminID == actor.UserID {
			return nil
		}
		return t.notify.Send(ctx, q, []string{adminID}, notify.Message{
			Kind:  "ticket",
			Title: fmt.Sprintf("Ticket #%d is yours", row.Number),
			Body:  row.Title,
			Link:  link(id),
		})
	})
}

// Move makes one of the transitions the workflow offers. Its guards ask the voter.
func (t *Tickets) Move(
	ctx context.Context,
	actor domain.Actor,
	id, transition, reason string,
) (Ticket, error) {
	v := validate.New()
	v.Text("reason", &reason, validate.Max(300))
	if err := v.Err(); err != nil {
		return Ticket{}, err
	}
	if !t.flow.Offers(transition) {
		return Ticket{}, domain.FieldErrors{"transition": "A ticket cannot do that."}
	}
	return t.change(ctx, actor, id, func(q *store.Queries, row store.Ticket) error {
		return t.move(ctx, q, actor, row, transition, reason)
	})
}

// Counts is how many tickets are in each place, of those the person may see.
func (t *Tickets) Counts(ctx context.Context, actor domain.Actor) (map[string]int64, error) {
	if !actor.Is(domain.RoleUser) {
		return nil, domain.ErrForbidden
	}
	var author *string
	if !actor.Is(domain.RoleAdmin) {
		author = &actor.UserID
	}
	out := map[string]int64{}
	for _, p := range t.flow.Places {
		out[string(p)] = 0
	}
	err := t.db.Read(ctx, func(q *store.Queries) error {
		rows, err := q.CountTicketsByPlace(ctx, author)
		for _, r := range rows {
			out[r.Name] = r.Count
		}
		return err
	})
	return out, err
}

// FindAdmins searches the people a ticket can be given to.
func (t *Tickets) FindAdmins(
	ctx context.Context,
	actor domain.Actor,
	f domain.Find,
) ([]domain.Choice, error) {
	if !actor.Is(domain.RoleAdmin) {
		return nil, domain.ErrForbidden
	}
	var out []domain.Choice
	err := t.db.Read(ctx, func(q *store.Queries) error {
		rows, err := q.OptionAdmins(ctx, store.OptionAdminsParams{
			Search: f.Search,
			Picked: f.Picked,
			Lim:    f.Limit,
		})
		for _, r := range rows {
			out = append(out, domain.Choice(r))
		}
		return err
	})
	return out, err
}

// change does something to a ticket the person can see, while nobody else can.
func (t *Tickets) change(
	ctx context.Context,
	actor domain.Actor,
	id string,
	do func(*store.Queries, store.Ticket) error,
) (Ticket, error) {
	err := t.db.InTx(ctx, actor, func(q *store.Queries) error {
		row, err := q.LockTicket(ctx, id)
		if err != nil {
			return err
		}
		if err := may.Check(ctx, actor, View, row); err != nil {
			return err
		}
		return do(q, row)
	})
	if err != nil {
		return Ticket{}, err
	}
	return t.Get(ctx, actor, id)
}
