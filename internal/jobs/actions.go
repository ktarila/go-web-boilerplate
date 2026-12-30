package jobs

// The module's actions: what the web server, the command line and the
// app ask of it.

import (
	"context"
	"sort"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/audit"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

// Kinds is every kind of job, by label.
func (q *Queue) Kinds() []Kind {
	out := []Kind{}
	for name, k := range q.kinds {
		out = append(out, Kind{name, k.label, k.hour >= 0})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Label < out[j].Label })
	return out
}

// Start queues a nightly job, for an admin who wants it now.
func (q *Queue) Start(ctx context.Context, actor domain.Actor, name string) (id string, err error) {
	if !actor.Is(domain.RoleAdmin) {
		return "", domain.ErrForbidden
	}
	if k, ok := q.kinds[name]; !ok || k.hour < 0 {
		return "", domain.Rule("There is no nightly job called " + name + ".")
	}
	err = q.db.InTx(ctx, actor, func(tx *store.Queries) error {
		if id, err = Enqueue(ctx, tx, name, nil); err != nil {
			return err
		}
		return audit.Note(ctx, tx, "started", "jobs", id, map[string]string{"kind": name})
	})
	return id, err
}

// List is a page of jobs, newest first. Admins only.
func (q *Queue) List(ctx context.Context, actor domain.Actor, s Search) (domain.Page[Job], error) {
	if !actor.Is(domain.RoleAdmin) {
		return domain.Page[Job]{}, domain.ErrForbidden
	}
	var rows []store.ListJobsRow
	err := q.db.Read(ctx, func(tx *store.Queries) (err error) {
		rows, err = tx.ListJobs(ctx, store.ListJobsParams{
			Status: s.Status,
			Kind:   s.Kind,
			Search: s.Text,
			Sort:   s.Sort,
			Lim:    s.Limit(),
			Off:    s.Offset(),
		})
		return err
	})
	var total int64
	var out []Job
	for _, r := range rows {
		total = r.Rows
		out = append(out, Job{
			ID:          r.ID,
			Kind:        r.Kind,
			Label:       q.label(r.Kind),
			Status:      r.Status,
			Progress:    int(r.Progress),
			Total:       int(r.Total),
			Attempts:    int(r.Attempts),
			MaxAttempts: int(r.MaxAttempts),
			Note:        r.Note,
			LastError:   r.LastError,
			CreatedAt:   r.CreatedAt,
			FinishedAt:  r.FinishedAt,
		})
	}
	return domain.NewPage(out, total, s.Paging), err
}

// Retry runs a failed job again. Admins only.
func (q *Queue) Retry(ctx context.Context, actor domain.Actor, id string) error {
	if !actor.Is(domain.RoleAdmin) {
		return domain.ErrForbidden
	}
	return q.db.InTx(ctx, actor, func(tx *store.Queries) error {
		if _, err := tx.GetJob(ctx, id); err != nil {
			return err
		}
		n, err := tx.RetryJob(ctx, id)
		if err != nil {
			return err
		}
		if n == 0 {
			return domain.Rule("Only a failed job can be retried.")
		}
		return audit.Note(ctx, tx, "retried", "jobs", id, nil)
	})
}

// Housekeep removes jobs that finished before then.
func (q *Queue) Housekeep(
	ctx context.Context,
	actor domain.Actor,
	before time.Time,
) (removed int64, err error) {
	err = q.db.InTx(ctx, actor, func(tx *store.Queries) error {
		removed, err = tx.DeleteOldJobs(ctx, &before)
		return err
	})
	return removed, err
}

// Due is how many jobs could be done now, and how long the oldest has waited. It is for
// the metrics, and says nothing of what they are.
func (q *Queue) Due(ctx context.Context) (waiting int64, oldest time.Duration, err error) {
	err = q.db.Read(ctx, func(tx *store.Queries) error {
		row, err := tx.CountDueJobs(ctx)
		waiting = row.Due
		oldest = time.Duration(row.OldestSeconds * float64(time.Second))
		return err
	})
	return waiting, oldest, err
}
