package tickets

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/jobs"
	"github.com/ktarila/go-web-boilerplate/internal/notify"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

// The module's jobs.
const (
	AnnounceJob   = "tickets.announce"
	CloseStaleJob = "tickets.close_stale"
)

// announcement is AnnounceJob's payload: the message class, in Messenger's
// terms. Keep to ids, and read the rest when the job runs.
type announcement struct {
	TicketID string `json:"ticketId"`
}

// RegisterJobs says how to do each job, and when the nightly one is due.
func (t *Tickets) RegisterJobs(q *jobs.Queue) {
	q.Register(AnnounceJob, "Tell the agents of a new ticket", t.announce)
	q.Nightly(CloseStaleJob, "Close tickets with no reply", 2, t.closeStale)
}

// announce tells every agent of a new ticket. A job can run twice, if its
// worker stops before it is marked done, so the first statement claims the
// announcement: the second run finds it taken and does nothing.
func (t *Tickets) announce(ctx context.Context, job jobs.Running) (string, error) {
	var in announcement
	if err := json.Unmarshal(job.Payload, &in); err != nil {
		return "", err
	}
	told := 0
	err := t.db.InTx(ctx, domain.Job(job.Kind), func(q *store.Queries) error {
		first, err := q.SetTicketAnnounced(ctx, in.TicketID)
		if err != nil || first == 0 {
			return err
		}
		r, err := q.GetTicket(ctx, in.TicketID)
		if err != nil {
			return err
		}
		agents, err := notify.WithRole(ctx, q, domain.RoleAgent)
		if err != nil {
			return err
		}
		told = len(agents)
		return t.notify.Send(ctx, q, agents, notify.Message{
			Kind:  "ticket",
			Title: fmt.Sprintf("New ticket #%d: %s", r.Ticket.Number, r.Ticket.Title),
			Body:  r.AuthorName + " wrote:\n\n" + r.Ticket.Body,
			Link:  link(r.Ticket.ID),
		})
	})
	if err == nil && told == 0 {
		return "Nobody to tell, or told already.", nil
	}
	return fmt.Sprintf("Told %d.", told), err
}

// closeStale closes the tickets answered and then quiet for as many days as
// the setting says. Each is its own transaction, so one that fails stops
// none of the others, and a second run carries on where the first stopped.
func (t *Tickets) closeStale(ctx context.Context, job jobs.Running) (string, error) {
	actor := domain.Job(job.Kind)
	var ids []string
	err := t.db.Read(ctx, func(q *store.Queries) error {
		days, err := closeAfter.Get(ctx, q)
		if err != nil {
			return err
		}
		ids, err = q.ListStaleTickets(ctx, time.Now().AddDate(0, 0, -days))
		return err
	})
	if err != nil {
		return "", err
	}
	for i, id := range ids {
		if err := t.db.InTx(ctx, actor, func(q *store.Queries) error {
			row, err := q.LockTicket(ctx, id)
			if err != nil || place(row) != Answered { // someone replied just now
				return err
			}
			return t.move(ctx, q, actor, row, "close", "No reply.")
		}); err != nil {
			return "", err
		}
		if err := job.Progress(ctx, i+1, len(ids)); err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("Closed %d.", len(ids)), nil
}
