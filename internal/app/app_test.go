package app_test

import (
	"slices"
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/app"
	"github.com/ktarila/go-web-boilerplate/internal/apptest"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
)

// Every table whose changes a trigger announces has been thought about: a
// module says who hears of it, if anyone, and what the audit log calls it.
func TestEveryAnnouncedTableIsDeclared(t *testing.T) {
	a := apptest.New(t)
	announced := apptest.One[map[string]bool](a, `SELECT jsonb_object_agg(name, audited) FROM (
		SELECT t.tgrelid::regclass::text AS name, bool_or(p.proname = 'audit') AS audited
		FROM pg_trigger t JOIN pg_proc p ON p.oid = t.tgfoid
		WHERE p.pronamespace = 'app'::regnamespace AND p.proname IN ('audit', 'announce', 'announce_user') AND NOT t.tgisinternal
		GROUP BY 1) announced`)
	tables := app.Tables()
	for table, audited := range announced {
		i := slices.IndexFunc(tables, func(d domain.Table) bool { return d.Name == table })
		if i < 0 {
			t.Errorf(
				"%s is announced, but no module's Tables says who hears of it: use domain.Nobody if nobody should",
				table,
			)
		} else if audited && tables[i].Label == "" {
			t.Errorf("%s is audited, but has no Label for the audit log to call it", table)
		}
	}
	for i, d := range tables {
		if _, ok := announced[d.Name]; !ok {
			t.Errorf("%s is declared, but no trigger announces it", d.Name)
		}
		if slices.ContainsFunc(tables[:i], func(e domain.Table) bool { return e.Name == d.Name }) {
			t.Errorf("%s is declared twice", d.Name)
		}
	}
}
