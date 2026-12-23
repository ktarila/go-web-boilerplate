package mail

import (
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/ktarila/go-web-boilerplate/db/dbtest"
)

// This test is inside the package, to pretend to be the mail server, and so
// cannot use apptest, which imports it.

func testDatabase(t *testing.T) string {
	t.Helper()
	return dbtest.New(t)
}

func execTest(t *testing.T, url, sql string) {
	t.Helper()
	c, err := pgx.Connect(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close(t.Context())
	if _, err := c.Exec(t.Context(), sql); err != nil {
		t.Fatal(err)
	}
}
