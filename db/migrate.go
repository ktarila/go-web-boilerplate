// Package db owns the schema: the embedded migrations and what applies them.
package db

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib" // database/sql, which goose needs
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

// Migration is one migration and whether it has been applied.
type Migration struct {
	Version   int64      `json:"version"`
	File      string     `json:"file"`
	AppliedAt *time.Time `json:"appliedAt"`
}

// Migrate applies every pending migration and returns the ones it applied.
func Migrate(ctx context.Context, url string) ([]Migration, error) {
	var done []Migration
	err := with(url, func(_ *sql.DB, p *goose.Provider) error {
		results, err := p.Up(ctx)
		if err != nil {
			return fmt.Errorf("apply migrations: %w", err)
		}
		done = fromResults(results)
		return nil
	})
	return done, err
}

// Rollback undoes the most recent migration.
func Rollback(ctx context.Context, url string) (Migration, error) {
	var undone Migration
	err := with(url, func(_ *sql.DB, p *goose.Provider) error {
		r, err := p.Down(ctx)
		if err != nil {
			return fmt.Errorf("roll back migration: %w", err)
		}
		undone = Migration{Version: r.Source.Version, File: r.Source.Path}
		return nil
	})
	return undone, err
}

// Status lists every migration.
func Status(ctx context.Context, url string) ([]Migration, error) {
	out := []Migration{}
	err := with(url, func(_ *sql.DB, p *goose.Provider) error {
		results, err := p.Status(ctx)
		if err != nil {
			return err
		}
		for _, r := range results {
			m := Migration{Version: r.Source.Version, File: r.Source.Path}
			if r.State == goose.StateApplied {
				m.AppliedAt = &r.AppliedAt
			}
			out = append(out, m)
		}
		return nil
	})
	return out, err
}

// Reset destroys everything in the database and builds it again. Callers must
// have refused production and asked first (see cli's db:reset).
func Reset(ctx context.Context, url string) error {
	err := with(url, func(conn *sql.DB, _ *goose.Provider) error {
		_, err := conn.ExecContext(
			ctx,
			`DROP SCHEMA IF EXISTS app CASCADE; DROP SCHEMA public CASCADE; CREATE SCHEMA public`,
		)
		return err
	})
	if err != nil {
		return fmt.Errorf("empty the database: %w", err)
	}
	_, err = Migrate(ctx, url)
	return err
}

func with(url string, fn func(*sql.DB, *goose.Provider) error) error {
	cfg, err := pgx.ParseConfig(url)
	if err != nil {
		return errors.New("the database URL is not valid") // err repeats the URL
	}
	// Postgres looks first in a schema named after the user, and ours is called
	// app: for a user of that name, every table would be made in there.
	cfg.RuntimeParams["search_path"] = "public"
	conn := stdlib.OpenDB(*cfg)
	defer conn.Close()
	// An advisory lock, so two servers starting together take turns.
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return err
	}
	files, err := fs.Sub(migrationFS, "migrations")
	if err != nil {
		return err
	}
	p, err := goose.NewProvider(goose.DialectPostgres, conn, files, goose.WithSessionLocker(locker))
	if err != nil {
		return err
	}
	return fn(conn, p)
}

func fromResults(results []*goose.MigrationResult) []Migration {
	out := []Migration{}
	for _, r := range results {
		out = append(out, Migration{Version: r.Source.Version, File: r.Source.Path})
	}
	return out
}

// Fingerprint names the migrations as they are: it changes when any does.
func Fingerprint() (string, error) {
	h := sha256.New()
	err := fs.WalkDir(migrationFS, "migrations", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := migrationFS.ReadFile(path)
		_, _ = fmt.Fprintf(h, "%s\x00%d\x00", path, len(data))
		h.Write(data)
		return err
	})
	return hex.EncodeToString(h.Sum(nil)), err
}
