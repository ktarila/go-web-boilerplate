package postgres_test

import (
	"context"
	"strings"
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

func TestAQueryIsExplained(t *testing.T) {
	d, ctx := open(t), context.Background()
	err := d.InTx(ctx, domain.Command("test"), func(q *store.Queries) error {
		return q.InsertJob(ctx, store.InsertJobParams{
			ID:      domain.NewID(),
			Kind:    "x",
			Payload: []byte("{}"),
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		what, sql string
		args      []any
		ran, bad  bool
		says      string
	}{
		{
			"one that an index fits",
			"SELECT * FROM jobs WHERE id = $1",
			[]any{domain.NewID()},
			true,
			false,
			"jobs_pkey",
		},
		{
			"one that none fits",
			"SELECT * FROM jobs WHERE note = $1",
			[]any{"done"},
			true,
			true,
			"no index fits",
		},
		{"one for every row", "SELECT * FROM jobs", nil, true, false, "asks for them all"},
		{
			"one that writes",
			"UPDATE jobs SET note = $1 WHERE note = $2",
			[]any{"changed", ""},
			false,
			true,
			"no index fits",
		},
	} {
		plan, err := d.Explain(ctx, c.sql, c.args)
		if err != nil {
			t.Errorf("%s: %v", c.what, err)
			continue
		}
		if plan.Ran != c.ran || !strings.Contains(plan.Text, "jobs") {
			t.Errorf("%s: %+v", c.what, plan)
		}
		if strings.Contains(plan.Text, "jobs_pkey") && len(plan.Advice) == 0 {
			continue // it uses the index already
		}
		if len(plan.Advice) != 1 || plan.Advice[0].Bad != c.bad ||
			!strings.Contains(plan.Advice[0].Says, c.says) {
			t.Errorf("%s: %+v", c.what, plan.Advice)
		}
	}
	if _, err := d.Explain(ctx, "SELECT * FROM nowhere", nil); err == nil {
		t.Error("it explained a query of no table")
	}
	err = d.Read(ctx, func(q *store.Queries) error {
		rows, err := q.ListJobs(ctx, store.ListJobsParams{Lim: 10})
		if err == nil && (len(rows) != 1 || rows[0].Note != "") {
			t.Errorf("explaining changed something: %+v", rows)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}
