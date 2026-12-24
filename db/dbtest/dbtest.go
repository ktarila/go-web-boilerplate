// Package dbtest gives each test a database of its own, already migrated.
//
// The migrations run once, into a template database named after them, and
// each test gets a copy, which Postgres makes in a moment. Tests no longer
// share a database, so packages run side by side, and none waits for
// another's locks.
package dbtest

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/ktarila/go-web-boilerplate/db"
)

var (
	once     sync.Once
	template string
	failed   error
	made     atomic.Int64
)

// New is the address of a new, migrated database, dropped when the test ends.
// make test-db says which server to use, with APP_TEST_DATABASE_URL.
func New(t testing.TB) string {
	t.Helper()
	base := os.Getenv("APP_TEST_DATABASE_URL")
	if base == "" {
		t.Skip("needs a database; run: make test-db")
	}
	u, err := url.Parse(base)
	if err != nil || !strings.HasSuffix(u.Path, "_test") {
		t.Fatal("APP_TEST_DATABASE_URL must name a database ending _test")
	}
	prefix := strings.TrimPrefix(u.Path, "/")
	once.Do(func() { template, failed = prepare(context.Background(), base, prefix) })
	if failed != nil {
		t.Fatal(failed)
	}
	name := fmt.Sprintf("%s_p%d_%d", prefix, os.Getpid(), made.Add(1))
	ctx := context.Background()
	if err := admin(ctx, base, func(c *pgx.Conn) error {
		_, err := c.Exec(ctx, fmt.Sprintf(`CREATE DATABASE %q TEMPLATE %q`, name, template))
		return err
	}); err != nil {
		t.Fatalf("copy the template: %v", err)
	}
	// Registered first, so it runs last, after the app has let go.
	t.Cleanup(func() {
		_ = admin(ctx, base, func(c *pgx.Conn) error {
			_, err := c.Exec(ctx, fmt.Sprintf(`DROP DATABASE IF EXISTS %q WITH (FORCE)`, name))
			return err
		})
	})
	u.Path = "/" + name
	return u.String()
}

// prepare makes the template for these migrations, unless another test
// process has, and clears away what earlier runs left.
func prepare(ctx context.Context, base, prefix string) (string, error) {
	sum, err := db.Fingerprint()
	if err != nil {
		return "", err
	}
	name := prefix + "_tpl_" + sum[:12]
	err = admin(ctx, base, func(c *pgx.Conn) error {
		// Test processes start together: one builds the template, the others wait.
		if _, err := c.Exec(ctx, `SELECT pg_advisory_lock(hashtext('dbtest template'))`); err != nil {
			return err
		}
		defer func() {
			_, _ = c.Exec(
				context.WithoutCancel(ctx),
				`SELECT pg_advisory_unlock(hashtext('dbtest template'))`,
			)
		}()

		rows, err := c.Query(
			ctx,
			`SELECT datname FROM pg_database WHERE datname LIKE $1 || '\_%'`,
			prefix,
		)
		if err != nil {
			return err
		}
		names, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		exists := false
		for _, n := range names {
			if n == name {
				exists = true
			} else if stale(prefix, n) {
				_, _ = c.Exec(ctx, fmt.Sprintf(`DROP DATABASE IF EXISTS %q WITH (FORCE)`, n))
			}
		}
		if exists {
			return nil
		}
		if _, err := c.Exec(ctx, fmt.Sprintf(`CREATE DATABASE %q`, name)); err != nil {
			return err
		}
		u, _ := url.Parse(base)
		u.Path = "/" + name
		if _, err := db.Migrate(ctx, u.String()); err != nil {
			_, _ = c.Exec(ctx, fmt.Sprintf(`DROP DATABASE IF EXISTS %q WITH (FORCE)`, name))
			return err
		}
		return nil
	})
	return name, err
}

// stale is a database left by an earlier run: a template for other
// migrations, or a test's copy whose process has gone.
func stale(prefix, name string) bool {
	rest := strings.TrimPrefix(name, prefix+"_")
	if strings.HasPrefix(rest, "tpl_") {
		return true
	}
	pid, _, ok := strings.Cut(strings.TrimPrefix(rest, "p"), "_")
	n, err := strconv.Atoi(pid)
	if !strings.HasPrefix(rest, "p") || !ok || err != nil {
		return false
	}
	return syscall.Kill(n, 0) == syscall.ESRCH
}

func admin(ctx context.Context, base string, fn func(*pgx.Conn) error) error {
	c, err := pgx.Connect(ctx, base)
	if err != nil {
		return err
	}
	defer func() { _ = c.Close(context.WithoutCancel(ctx)) }()
	return fn(c)
}
