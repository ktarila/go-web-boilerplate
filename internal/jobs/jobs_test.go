package jobs_test

import (
	"context"
	"errors"
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/apptest"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/jobs"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

func TestJobs(t *testing.T) {
	a, ctx := apptest.New(t), t.Context()
	add := func(kind string, fail error) {
		t.Helper()
		err := a.DB.InTx(ctx, apptest.Admin, func(q *store.Queries) error {
			if _, err := jobs.Enqueue(ctx, q, kind, map[string]int{"n": 5}); err != nil {
				return err
			}
			return fail
		})
		if !errors.Is(err, fail) {
			t.Fatal(err)
		}
	}
	run := func() bool {
		t.Helper()
		ran, err := a.Jobs.RunOnce(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return ran
	}
	now := func() { a.SQL(`UPDATE jobs SET run_after = now()`) }
	status := func(kind string) string {
		return apptest.One[string](a, `SELECT status FROM jobs WHERE kind = $1`, kind)
	}

	a.Jobs.Register("good", "Good", func(ctx context.Context, j jobs.Running) (string, error) {
		return "did " + string(j.Payload), j.Progress(ctx, 1, 2)
	})
	tries := 0
	a.Jobs.Register("bad", "Bad", func(context.Context, jobs.Running) (string, error) {
		tries++
		return "", errors.New("no luck")
	})
	a.Jobs.Register("crash", "Crash", func(context.Context, jobs.Running) (string, error) {
		panic("oh no")
	})

	add("good", errors.New("the change was not saved"))
	if run() {
		t.Error("a job ran for a change that was never saved")
	}
	add("good", nil)
	if !run() ||
		status("good") != "succeeded" ||
		apptest.One[string](a, `SELECT note FROM jobs WHERE kind = 'good'`) != `did {"n": 5}` {
		t.Error("the good job did not work")
	}

	add("crash", nil)
	if !run() || status("crash") != "queued" {
		t.Errorf("a job that crashed is %s", status("crash"))
	}
	a.SQL(`DELETE FROM jobs WHERE kind = 'crash'`)

	add("bad", nil)
	for range 5 {
		now()
		run()
	}
	now()
	if run() || tries != 5 || status("bad") != "failed" {
		t.Errorf("after %d tries it is %s", tries, status("bad"))
	}
	id := apptest.One[string](a, `SELECT id::text FROM jobs WHERE kind = 'bad'`)
	if err := a.Jobs.Retry(ctx, domain.Web("x", nil), id); !errors.Is(err, domain.ErrForbidden) {
		t.Error(err)
	}
	if err := a.Jobs.Retry(ctx, apptest.Admin, id); err != nil {
		t.Error(err)
	}
	if err := a.Jobs.Retry(ctx, apptest.Admin, id); err == nil {
		t.Error("a job that has not failed was retried")
	}
	if !run() || tries != 6 {
		t.Error("retrying did not run it")
	}

	// A worker that died in the middle.
	a.SQL(
		`UPDATE jobs SET status = 'running', locked_at = now() - interval '9 minutes', attempts = 1 WHERE kind = 'bad'`,
	)
	if run() {
		t.Error("took a job that may still be running")
	}
	a.SQL(`UPDATE jobs SET locked_at = now() - interval '11 minutes' WHERE kind = 'bad'`)
	if !run() {
		t.Error("left a job whose worker died")
	}

	if _, err := a.Jobs.Start(ctx, apptest.Admin, "good"); err == nil {
		t.Error("started a job that is not a nightly one")
	}
	if _, err := a.Jobs.Start(ctx, apptest.Admin, "housekeeping"); err != nil {
		t.Error(err)
	}
	if !run() || status("housekeeping") != "succeeded" {
		t.Errorf(
			"housekeeping is %s: %s",
			status("housekeeping"),
			apptest.One[string](a, `SELECT last_error FROM jobs WHERE kind = 'housekeeping'`),
		)
	}
}

func TestNightlyJobsAreQueuedOnceADay(t *testing.T) {
	a, ctx := apptest.New(t), t.Context()
	ran := 0
	a.Jobs.Nightly("midnight", "Midnight", 0, func(context.Context, jobs.Running) (string, error) {
		ran++
		return "", nil
	})
	for range 3 {
		if err := a.Jobs.Schedule(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if n := apptest.One[int](a, `SELECT count(*) FROM jobs WHERE kind = 'midnight'`); n != 1 {
		t.Errorf("queued %d times", n)
	}
	a.SQL(`UPDATE jobs SET created_at = now() - interval '1 day'`)
	if err := a.Jobs.Schedule(ctx); err != nil {
		t.Fatal(err)
	}
	if n := apptest.One[int](a, `SELECT count(*) FROM jobs WHERE kind = 'midnight'`); n != 2 {
		t.Errorf("queued %d times in two days", n)
	}
}
