package files_test

import (
	"bytes"
	"errors"
	"slices"
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/apptest"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/files"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

func TestARecordKeepsTheFilesItIsGiven(t *testing.T) {
	a := apptest.New(t)
	ctx, actor := t.Context(), apptest.Admin
	upload := func(name string) string {
		f, err := a.Files.Upload(ctx, actor, picture, name, bytes.NewReader(png))
		if err != nil {
			t.Fatal(err)
		}
		return f.ID
	}
	record, other := domain.NewID(), domain.NewID()
	keep := func(owner string, ids ...string) ([]string, error) {
		var column []byte
		err := a.DB.InTx(ctx, actor, func(q *store.Queries) (err error) {
			column, err = files.Keep(ctx, q, actor, picture, owner, ids)
			return err
		})
		var names []string
		for _, f := range files.Kept(column) {
			names = append(names, f.Name)
		}
		return names, err
	}

	one, two, three := upload("1.png"), upload("2.png"), upload("3.png")
	if got, err := keep(record, one, two, one); err != nil || !slices.Equal(got, []string{"1.png", "2.png"}) {
		t.Fatalf("at first: %v, %v", got, err)
	}
	if _, err := keep(other, one); !errors.Is(err, files.ErrNotYours) {
		t.Errorf("another record took one: %v", err)
	}
	if got, err := keep(record, three, two); err != nil || !slices.Equal(got, []string{"3.png", "2.png"}) {
		t.Errorf("after a change: %v, %v", got, err)
	}

	for name, c := range map[string]struct {
		owner, id string
		kind      files.Kind
		ok        bool
	}{
		"its own":         {record, two, picture, true},
		"one left out":    {record, one, picture, false},
		"another's":       {other, two, picture, false},
		"another kind":    {record, two, report, false},
		"one not there":   {record, domain.NewID(), picture, false},
		"one not kept":    {record, upload("4.png"), picture, false},
		"for no record":   {"", upload("5.png"), picture, false},
		"not even an id":  {record, "../x", picture, false},
		"an id and spoof": {record, two + "/..", picture, false},
	} {
		r, f, err := a.Files.OpenOf(ctx, c.owner, c.id, c.kind)
		if err == nil {
			_ = r.Close()
		}
		if c.ok && (err != nil || f.Name != "2.png") || !c.ok && !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("%s: %+v, %v", name, f, err)
		}
	}

	err := a.DB.InTx(ctx, actor, func(q *store.Queries) error {
		return files.RemoveAll(ctx, q, record)
	})
	if err != nil {
		t.Fatal(err)
	}
	if n := apptest.One[int](a, `SELECT count(*) FROM files WHERE owner_id = $1`, record); n != 0 {
		t.Errorf("%d are left of a record that is gone", n)
	}
}
