package mail

// The module's actions: what the web server, the command line and the
// app ask of it.

import (
	"context"
	"strings"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/audit"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

// List is a page of emails, newest first. Admins only.
func (o *Outbox) List(
	ctx context.Context,
	actor domain.Actor,
	s Search,
) (domain.Page[Email], error) {
	if !actor.Is(domain.RoleAdmin) {
		return domain.Page[Email]{}, domain.ErrForbidden
	}
	var rows []store.ListEmailsRow
	err := o.db.Read(ctx, func(q *store.Queries) (err error) {
		rows, err = q.ListEmails(ctx, store.ListEmailsParams{
			Status: s.Status,
			Search: s.Text,
			Sort:   s.Sort,
			Lim:    s.Limit(),
			Off:    s.Offset(),
		})
		return err
	})
	var total int64
	var out []Email
	for _, r := range rows {
		total = r.Total
		out = append(out, Email{
			r.ID,
			r.ToAddress,
			r.Subject,
			r.Status,
			int(r.Attempts),
			int(r.MaxAttempts),
			r.LastError,
			r.CreatedAt,
			r.SentAt,
		})
	}
	return domain.NewPage(out, total, s.Paging), err
}

// Read is one email with what it said, private links left out. Admins only.
func (o *Outbox) Read(ctx context.Context, actor domain.Actor, id string) (out Opened, err error) {
	if !actor.Is(domain.RoleAdmin) {
		return out, domain.ErrForbidden
	}
	if !domain.IsID(id) {
		return out, domain.ErrNotFound
	}
	err = o.db.Read(ctx, func(q *store.Queries) error {
		r, err := q.GetEmail(ctx, id)
		if err != nil {
			return err
		}
		out = Opened{
			Email: Email{
				r.ID,
				r.ToAddress,
				r.Subject,
				r.Status,
				int(r.Attempts),
				int(r.MaxAttempts),
				r.LastError,
				r.CreatedAt,
				r.SentAt,
			},
			HTML: onScreen(r.ViewBody),
		}
		return nil
	})
	return out, err
}

// Retry sends a failed email again. Admins only.
func (o *Outbox) Retry(ctx context.Context, actor domain.Actor, id string) error {
	if !actor.Is(domain.RoleAdmin) {
		return domain.ErrForbidden
	}
	return o.db.InTx(ctx, actor, func(q *store.Queries) error {
		n, err := q.RetryEmail(ctx, id)
		if err != nil {
			return err
		}
		if n == 0 {
			return domain.Rule("Only a failed email can be retried.")
		}
		return audit.Note(ctx, q, "retried", "emails", id, nil)
	})
}

// SendTest queues an email that proves email works. Admins only.
func (o *Outbox) SendTest(ctx context.Context, actor domain.Actor, to string) error {
	if !actor.Is(domain.RoleAdmin) {
		return domain.ErrForbidden
	}
	to = strings.TrimSpace(to)
	if !ValidAddress(to) {
		return domain.FieldErrors{"to": "Enter a valid email address."}
	}
	return o.db.InTx(ctx, actor, func(q *store.Queries) error {
		return Enqueue(ctx, q, to, Content{
			Subject:    "Test email",
			Heading:    "Email is working",
			Paragraphs: []string{"This is a test. Nothing needs doing."},
		})
	})
}

// Housekeep removes emails sent, or given up on, before then.
func (o *Outbox) Housekeep(
	ctx context.Context,
	actor domain.Actor,
	before time.Time,
) (removed int64, err error) {
	err = o.db.InTx(ctx, actor, func(q *store.Queries) error {
		removed, err = q.DeleteOldEmails(ctx, before)
		return err
	})
	return removed, err
}

// Due is how many emails could be sent now, and how long the oldest has waited. It is for
// the metrics, and says nothing of what they are.
func (o *Outbox) Due(ctx context.Context) (waiting int64, oldest time.Duration, err error) {
	err = o.db.Read(ctx, func(tx *store.Queries) error {
		row, err := tx.CountDueEmails(ctx)
		waiting = row.Due
		oldest = time.Duration(row.OldestSeconds * float64(time.Second))
		return err
	})
	return waiting, oldest, err
}
