// Package jobs does work in the background. A job is saved in the same
// transaction as the change that asked for it, so it happens exactly when the
// change does, and survives a restart.
//
// A worker that dies partway leaves its job to be run again, so every
// handler must be safe to repeat.
package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"sync"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/postgres"
	"github.com/ktarila/go-web-boilerplate/internal/store"
	"github.com/ktarila/go-web-boilerplate/internal/tracing"
)

// Handler does one kind of job. note says what it did, for the jobs page. An
// error is tried again later, up to five times in all.
type Handler func(ctx context.Context, job Running) (note string, err error)

// Running is a job being done.
type Running struct {
	ID      string
	Kind    string
	Payload json.RawMessage
	queue   *Queue
}

// Progress records how far the job has got. A job that may take longer than
// ten minutes must call it now and then, or it is taken to have died.
func (r Running) Progress(ctx context.Context, done, total int) error {
	return r.queue.db.InTx(ctx, domain.Job(r.Kind), func(q *store.Queries) error {
		return q.SetJobProgress(ctx, store.SetJobProgressParams{
			ID:       r.ID,
			Progress: int32(done),
			Total:    int32(total),
		})
	})
}

type kind struct {
	label   string
	handler Handler
	// nightly jobs are queued at this hour, in domain.Zone; -1 for the rest.
	hour int
}

// Queue holds and runs jobs.
type Queue struct {
	db     *postgres.DB
	logger *slog.Logger
	kinds  map[string]kind
	onDone OnDone
}

// How a try at a job ended.
const (
	Succeeded = "succeeded"
	Retrying  = "retrying" // it failed, and will be tried again
	Failed    = "failed"   // for the last time
)

// OnDone hears of each try at a job: Succeeded, Retrying or Failed.
type OnDone func(kind, result string, took time.Duration)

// Tables are the module's: who hears of a change, and their names in the audit log.
var Tables = []domain.Table{{Name: "jobs", Label: "Job", Heard: domain.HeardBy(domain.RoleAdmin)}}

// New makes a queue. Register its handlers before Run.
func New(db *postgres.DB, logger *slog.Logger) *Queue {
	return &Queue{
		db:     db,
		logger: logger,
		kinds:  map[string]kind{},
		onDone: func(string, string, time.Duration) {},
	}
}

// OnDone has fn told of each try at a job, from any goroutine. Call it before Run.
func (q *Queue) OnDone(fn OnDone) { q.onDone = fn }

// Register says how to do a kind of job. label is what people call it.
func (q *Queue) Register(name, label string, h Handler) { q.kinds[name] = kind{label, h, -1} }

// Nightly also queues it at that hour (domain.Zone) every day.
func (q *Queue) Nightly(name, label string, hour int, h Handler) {
	q.kinds[name] = kind{label, h, hour}
}

// Kind is a kind of job.
type Kind struct {
	Name  string `json:"name"`
	Label string `json:"label"`
	// Nightly jobs can also be started by hand.
	Nightly bool `json:"nightly"`
}

// Enqueue adds a job to the caller's transaction, and returns its id.
func Enqueue(ctx context.Context, q *store.Queries, kind string, payload any) (string, error) {
	if payload == nil {
		payload = struct{}{}
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	id := domain.NewID()
	tracing.Queued(ctx, kind, id)
	return id, q.InsertJob(ctx, store.InsertJobParams{ID: id, Kind: kind, Payload: b})
}

// Job is a job as the jobs page shows it.
type Job struct {
	ID          string     `json:"id"`
	Kind        string     `json:"kind"`
	Label       string     `json:"label"`
	Status      string     `json:"status" enum:"queued,running,succeeded,failed"`
	Progress    int        `json:"progress"`
	Total       int        `json:"total"`
	Attempts    int        `json:"attempts"`
	MaxAttempts int        `json:"maxAttempts"`
	Note        string     `json:"note"`
	LastError   string     `json:"lastError"`
	CreatedAt   time.Time  `json:"createdAt"`
	FinishedAt  *time.Time `json:"finishedAt"`
}

// Search narrows the list. An empty field does not.
type Search struct {
	Text   string `query:"search"`
	Status string `query:"status" enum:"queued,running,succeeded,failed"`
	Kind   string `query:"kind"`
	domain.Paging
}

func (q *Queue) label(name string) string {
	if k, ok := q.kinds[name]; ok {
		return k.label
	}
	return name
}

// staleAfter is how long a job may go without Progress before it is taken to
// have lost its worker.
const staleAfter = 10 * time.Minute

// RunOnce does the next job due, and reports whether there was one.
func (q *Queue) RunOnce(ctx context.Context) (bool, error) {
	var row store.Job
	quiet := tracing.Quiet(ctx) // only the job itself is in a trace
	err := q.db.InTx(quiet, domain.Job("jobs"), func(tx *store.Queries) (err error) {
		row, err = tx.ClaimJob(quiet, int32(staleAfter.Seconds()))
		return err
	})
	if errors.Is(err, domain.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	start := time.Now()
	traced, done := tracing.Job(ctx, row.Kind, row.ID, int(row.Attempts))
	note, runErr := q.run(traced, Running{
		ID:      row.ID,
		Kind:    row.Kind,
		Payload: row.Payload,
		queue:   q,
	})
	done(runErr)
	took := time.Since(start)

	result := Succeeded
	if runErr != nil {
		result = Retrying
		if row.Attempts >= row.MaxAttempts {
			result = Failed
		}
	}
	err = q.db.InTx(quiet, domain.Job("jobs"), func(tx *store.Queries) error {
		if runErr != nil {
			q.logger.WarnContext(
				traced,
				"job failed",
				"job", row.ID,
				"kind", row.Kind,
				"attempt", row.Attempts,
				"error", runErr,
			)
			return tx.FailJob(quiet, store.FailJobParams{ID: row.ID, LastError: runErr.Error()})
		}
		return tx.FinishJob(quiet, store.FinishJobParams{ID: row.ID, Note: note})
	})
	if err == nil {
		q.onDone(row.Kind, result, took)
	}
	return true, err
}

func (q *Queue) run(ctx context.Context, r Running) (note string, err error) {
	defer func() {
		if v := recover(); v != nil {
			q.logger.ErrorContext(
				ctx,
				"job panicked",
				"job", r.ID,
				"kind", r.Kind,
				"panic", v,
				"stack", string(debug.Stack()),
			)
			err = fmt.Errorf("it crashed: %v", v)
		}
	}()
	k, ok := q.kinds[r.Kind]
	if !ok {
		return "", fmt.Errorf("nothing here knows how to do a %q job", r.Kind)
	}
	return k.handler(ctx, r)
}

// Run does jobs until ctx ends, finishing the ones it has started.
func (q *Queue) Run(ctx context.Context) {
	var wg sync.WaitGroup
	wg.Go(func() {
		Poll(ctx, q.logger, time.Minute, func(ctx context.Context) (bool, error) {
			return false, q.Schedule(ctx)
		})
	})
	for range 2 {
		wg.Go(func() { Poll(ctx, q.logger, 2*time.Second, q.RunOnce) })
	}
	wg.Wait()
}

// Poll calls do until ctx ends: at once while there is more to do, and
// otherwise every so often. Work in hand is finished rather than cut off.
func Poll(
	ctx context.Context,
	logger *slog.Logger,
	every time.Duration,
	do func(context.Context) (more bool, err error),
) {
	for ctx.Err() == nil {
		more, err := do(context.WithoutCancel(ctx))
		if err != nil {
			logger.ErrorContext(ctx, "background work", "error", err)
		}
		if more && err == nil {
			continue
		}
		select {
		case <-ctx.Done():
		case <-time.After(every):
		}
	}
}

// Schedule queues the nightly jobs whose hour has come today.
func (q *Queue) Schedule(ctx context.Context) error {
	now := time.Now().In(domain.Zone)
	return q.db.InTx(ctx, domain.Job("schedule"), func(tx *store.Queries) error {
		if err := tx.LockSchedule(ctx); err != nil {
			return err
		}
		for name, k := range q.kinds {
			due := time.Date(now.Year(), now.Month(), now.Day(), k.hour, 0, 0, 0, domain.Zone)
			if k.hour < 0 || now.Before(due) {
				continue
			}
			if _, err := tx.ScheduleJob(ctx, store.ScheduleJobParams{
				ID:    domain.NewID(),
				Kind:  name,
				Since: due,
			}); err != nil {
				return err
			}
		}
		return nil
	})
}
