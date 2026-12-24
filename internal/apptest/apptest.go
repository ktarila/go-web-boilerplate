// Package apptest starts the whole app for a test: an empty database,
// files kept in memory, and email that goes nowhere. It is KernelTestCase,
// with a database for each test in place of a rolled-back transaction.
package apptest

import (
	"log/slog"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/ktarila/go-web-boilerplate/db/dbtest"
	"github.com/ktarila/go-web-boilerplate/internal/app"
	"github.com/ktarila/go-web-boilerplate/internal/auth"
	"github.com/ktarila/go-web-boilerplate/internal/config"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/storage"
	"github.com/ktarila/go-web-boilerplate/internal/users"
)

// Password is every test user's.
const Password = "correct horse battery"

// Admin acts as the command line, which may do anything.
var Admin = domain.Command("test")

// App is the app under test.
type App struct {
	*app.App
	// Bucket holds the files, in memory.
	Bucket *storage.Memory
	conn   *pgx.Conn
	t      *testing.T
}

// quick makes passwords quick to check, once, before any test reads it.
var quick sync.Once

// New starts the app, on a database of its own (see dbtest). Nothing is
// shared, so the test runs alongside the others.
func New(t *testing.T) *App {
	t.Helper()
	t.Parallel()
	quick.Do(func() { auth.Cost = bcrypt.MinCost })
	url := dbtest.New(t)
	cfg := &config.Config{
		Env:         "dev",
		BaseURL:     "http://localhost",
		DatabaseURL: url,
		Secret:      config.DevSecret,
		Zone:        domain.Zone,
		SMTP:        config.SMTP{Host: "127.0.0.1", Port: 1, From: "App <no-reply@example.com>"},
	}
	bucket := storage.NewMemory()
	a, err := app.OpenWith(t.Context(), cfg, slog.New(slog.DiscardHandler), bucket)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)
	conn, err := pgx.Connect(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close(t.Context()) })
	return &App{a, bucket, conn, t}
}

// RunJobs does every job that is waiting, as a worker would.
func (a *App) RunJobs() {
	a.t.Helper()
	for {
		ran, err := a.Jobs.RunOnce(a.t.Context())
		if err != nil {
			a.t.Fatal(err)
		}
		if !ran {
			return
		}
	}
}

// SQL changes the database behind the app's back.
func (a *App) SQL(sql string, args ...any) {
	a.t.Helper()
	if _, err := a.conn.Exec(a.t.Context(), sql, args...); err != nil {
		a.t.Fatal(err)
	}
}

// One reads a single value from the database.
func One[T any](a *App, sql string, args ...any) (v T) {
	a.t.Helper()
	if err := a.conn.QueryRow(a.t.Context(), sql, args...).Scan(&v); err != nil {
		a.t.Fatalf("%s: %v", sql, err)
	}
	return v
}

// User makes a user, and returns their id.
func (a *App) User(email string, roles ...domain.Role) string {
	a.t.Helper()
	id, err := a.Users.Add(a.t.Context(), Admin, users.Account{
		Email:    email,
		Name:     strings.Split(email, "@")[0],
		Password: Password,
		Roles:    roles,
	})
	if err != nil {
		a.t.Fatal(err)
	}
	return id
}

// SignIn signs a user in.
func (a *App) SignIn(email string) (users.Grant, domain.Actor) {
	a.t.Helper()
	g, err := a.Users.SignIn(a.t.Context(), "192.0.2.1", email, Password)
	if err != nil {
		a.t.Fatal(err)
	}
	return g, a.Actor(g)
}

// Actor is who a sign-in is.
func (a *App) Actor(g users.Grant) domain.Actor {
	a.t.Helper()
	actor, _, err := a.Users.Authenticate(a.t.Context(), g.Token)
	if err != nil {
		a.t.Fatal(err)
	}
	return actor
}

var linkInEmail = regexp.MustCompile(`/set-password#(\S+)`)

// PasswordLink is the secret in the last email to someone.
func (a *App) PasswordLink(to string) string {
	a.t.Helper()
	text := One[string](
		a,
		`SELECT text_body FROM emails WHERE to_address = $1 ORDER BY created_at DESC LIMIT 1`,
		to,
	)
	m := linkInEmail.FindStringSubmatch(text)
	if m == nil {
		a.t.Fatalf("no link in:\n%s", text)
	}
	return m[1]
}

// Try runs SQL that is expected to fail.
func (a *App) Try(sql string) error {
	_, err := a.conn.Exec(a.t.Context(), sql)
	return err
}
