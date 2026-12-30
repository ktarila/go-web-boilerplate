package postgres_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/ktarila/go-web-boilerplate/db/dbtest"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/postgres"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

// open connects to the test database, freshly built. make test-db sets its URL.
func open(t *testing.T) *postgres.DB {
	t.Helper()
	url := dbtest.New(t)
	d, err := postgres.Open(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Close)
	return d
}

func TestAWriteKnowsWhoIsActingAndTheNextOneDoesNotInheritIt(t *testing.T) {
	d, ctx := open(t), context.Background()
	account, admin := domain.NewID(), domain.NewID()

	err := d.InTx(
		ctx,
		domain.Actor{Source: domain.SourceWeb, UserID: account, ImpersonatorID: admin},
		func(q *store.Queries) error {
			got, err := q.CurrentActor(ctx)
			if err == nil && (got.ActorID != account || got.ImpersonatorID != admin || got.Source != "web") {
				t.Errorf("got %+v", got)
			}
			return err
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	// The same pooled connection may well serve these.
	for range 30 {
		err = d.InTx(ctx, domain.Command("patrick"), func(q *store.Queries) error {
			got, err := q.CurrentActor(ctx)
			if err == nil &&
				(got.ActorID != "" ||
					got.ImpersonatorID != "" ||
					got.Source != "cli" ||
					got.Label != "patrick") {
				t.Errorf("a command was recorded as %+v", got)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	err = d.Read(ctx, func(q *store.Queries) error {
		got, err := q.CurrentActor(ctx)
		if err == nil && (got.ActorID != "" || got.Source != "") {
			t.Errorf("a read was recorded as %+v", got)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestAWriteByNobodyIsRefused(t *testing.T) {
	d := open(t)
	for _, nobody := range []domain.Actor{
		{},
		{Source: domain.SourceWeb},
		{Source: domain.SourceJob},
		{UserID: domain.NewID()},
	} {
		err := d.InTx(t.Context(), nobody, func(*store.Queries) error {
			t.Error("it ran")
			return nil
		})
		if !errors.Is(err, postgres.ErrNoActor) {
			t.Errorf("%+v: %v", nobody, err)
		}
	}
}

func TestEveryQueryIsReported(t *testing.T) {
	d, ctx := open(t), t.Context() // not a web request
	failures := map[string][]bool{}
	d.OnQuery(func(name string, _ time.Duration, failed bool) {
		failures[name] = append(failures[name], failed)
	})
	add := func(id string) error {
		return d.InTx(ctx, domain.Command("test"), func(q *store.Queries) error {
			return q.InsertJob(ctx, store.InsertJobParams{ID: id, Kind: "x", Payload: []byte("{}")})
		})
	}
	id := domain.NewID()
	if err := add(id); err != nil {
		t.Fatal(err)
	}
	if err := add(id); !errors.Is(err, domain.ErrConflict) {
		t.Fatal(err)
	}
	if got := failures["InsertJob"]; !slices.Equal(got, []bool{false, true}) {
		t.Errorf("InsertJob failed: %v", got)
	}
	if len(failures[""]) == 0 {
		t.Error("BEGIN and COMMIT were not reported")
	}
	if s := d.Stats(); s.Max != 20 || s.InUse != 0 {
		t.Errorf("%+v", s)
	}
}
