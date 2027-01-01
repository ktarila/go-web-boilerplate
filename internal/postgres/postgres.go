// Package postgres is the only way to the database. Its interface is two
// functions: Read, whose transaction cannot write, and InTx, which can and
// must say who is acting. There is no third way, so no change goes
// unattributed in the audit log.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/reqctx"
	"github.com/ktarila/go-web-boilerplate/internal/store"
	"github.com/ktarila/go-web-boilerplate/internal/tracing"
)

// ErrNoActor means a write did not say who was making it. It is a bug.
var ErrNoActor = errors.New("a database write must say who is acting")

// DB is the connection pool.
type DB struct {
	pool   *pgxpool.Pool
	tracer *tracer
}

// Open connects, and fails if the database cannot be reached.
func Open(ctx context.Context, url string) (*DB, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, errors.New("the database URL is not valid") // err repeats the URL
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = "public" // see db/migrate.go
	t := &tracer{}
	cfg.ConnConfig.Tracer = t
	cfg.MaxConns = 20
	cfg.MaxConnLifetime = 30 * time.Minute
	cfg.MaxConnIdleTime = 5 * time.Minute
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("open the database: %w", err)
	}
	db := &DB{pool: pool, tracer: t}
	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := db.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("reach the database: %w", err)
	}
	return db, nil
}

// Close releases the pool.
func (d *DB) Close() { d.pool.Close() }

// Ping checks the database answers.
func (d *DB) Ping(ctx context.Context) error { return d.pool.Ping(ctx) }

// OnQuery has fn told of every query from now on: its name in db/queries, or ""
// for BEGIN and the like, and how long it took. fn must be safe to call from any
// goroutine.
func (d *DB) OnQuery(fn func(name string, took time.Duration, failed bool)) {
	d.tracer.all.Store(&fn)
}

// Stats is the state of the connection pool.
type Stats struct {
	InUse, Idle, Max int32
	// Waits is how often no connection was free, and Waited the time that took.
	Waits  int64
	Waited time.Duration
}

// Stats is the state of the connection pool.
func (d *DB) Stats() Stats {
	s := d.pool.Stat()
	return Stats{
		InUse:  s.AcquiredConns(),
		Idle:   s.IdleConns(),
		Max:    s.MaxConns(),
		Waits:  s.EmptyAcquireCount(),
		Waited: s.EmptyAcquireWaitTime(),
	}
}

// Read runs fn in a transaction that Postgres will not let write.
func (d *DB) Read(ctx context.Context, fn func(*store.Queries) error) error {
	return d.run(
		ctx,
		pgx.TxOptions{AccessMode: pgx.ReadOnly},
		func(_ pgx.Tx, q *store.Queries) error {
			return fn(q)
		},
	)
}

// InTx runs fn in a transaction on behalf of actor: committed if fn returns
// nil, rolled back on an error or a panic.
func (d *DB) InTx(ctx context.Context, actor domain.Actor, fn func(*store.Queries) error) error {
	if !actor.Known() {
		return ErrNoActor
	}
	return d.run(ctx, pgx.TxOptions{}, func(tx pgx.Tx, q *store.Queries) error {
		// The final true makes each setting local to this transaction. Without it
		// the setting would stay on the pooled connection, and the next request to
		// borrow it would be recorded under this person's name.
		const who = `SELECT set_config('app.actor_id', $1, true), set_config('app.impersonator_id', $2, true),
		                  set_config('app.actor_source', $3, true), set_config('app.actor_label', $4, true),
		                  set_config('app.ip', $5, true)`
		if _, err := tx.Exec(
			ctx,
			who,
			actor.UserID,
			actor.ImpersonatorID,
			string(actor.Source),
			actor.Label,
			reqctx.Place(ctx),
		); err != nil {
			return fmt.Errorf("record who is acting: %w", err)
		}
		return fn(q)
	})
}

func (d *DB) run(
	ctx context.Context,
	opts pgx.TxOptions,
	fn func(pgx.Tx, *store.Queries) error,
) (err error) {
	action, done := tracing.Action(ctx, opts.AccessMode != pgx.ReadOnly)
	defer func() { done(err) }()
	tx, err := d.pool.BeginTx(ctx, opts)
	if err != nil {
		return fmt.Errorf("begin a transaction: %w", err)
	}
	// After a commit this does nothing. The context outlives ctx so that a
	// cancelled request still rolls back.
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	q := store.New(tx)
	if action != nil {
		q = store.New(within{tx, action})
	}
	if err := fn(tx, q); err != nil {
		return Translate(err)
	}
	changes := changesOf(ctx, tx, opts)
	if err := tx.Commit(ctx); err != nil {
		return Translate(err)
	}
	tracing.Changed(ctx, changes)
	return nil
}

// changesOf is what the transaction has written to the audit log, for the Dev toolbar. In
// production it asks nothing.
func changesOf(ctx context.Context, tx pgx.Tx, opts pgx.TxOptions) []tracing.Change {
	if opts.AccessMode == pgx.ReadOnly || !tracing.WantsChanges(ctx) {
		return nil
	}
	var out []tracing.Change
	// In a savepoint, so that a failure here does not undo the work.
	_ = pgx.BeginFunc(tracing.Quiet(ctx), tx, func(tx pgx.Tx) error {
		rows, err := tx.Query(
			tracing.Quiet(ctx),
			`SELECT action, subject, subject_id, changes FROM audit_log
			 WHERE at >= now() AND xmin = pg_current_xact_id()::xid ORDER BY id LIMIT 100`,
		)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[tracing.Change])
		return err
	})
	return out
}

// Translate turns a Postgres error into a domain error, so no caller needs to
// know an SQLSTATE.
func Translate(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch pg.Code {
		case "23505": // unique_violation
			return fmt.Errorf("%w: %s", domain.ErrConflict, pg.ConstraintName)
		case "22P02": // an id that is not a uuid names nothing
			return domain.ErrNotFound
		case "23502", "23503", "23514": // not null, foreign key, check
			return fmt.Errorf("%w: %s", domain.ErrInvalidInput, pg.ConstraintName)
		}
	}
	return err
}
