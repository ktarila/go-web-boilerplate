// Package app puts the modules together. It is the container, written out by
// hand: every module is made here, once, and given what it needs. The web
// server, the worker and the command line all start from Open, so they run
// the same code.
package app

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/audit"
	"github.com/ktarila/go-web-boilerplate/internal/auth"
	"github.com/ktarila/go-web-boilerplate/internal/cms"
	"github.com/ktarila/go-web-boilerplate/internal/config"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/exports"
	"github.com/ktarila/go-web-boilerplate/internal/files"
	"github.com/ktarila/go-web-boilerplate/internal/jobs"
	"github.com/ktarila/go-web-boilerplate/internal/live"
	"github.com/ktarila/go-web-boilerplate/internal/mail"
	"github.com/ktarila/go-web-boilerplate/internal/metrics"
	"github.com/ktarila/go-web-boilerplate/internal/notify"
	"github.com/ktarila/go-web-boilerplate/internal/postgres"
	"github.com/ktarila/go-web-boilerplate/internal/settings"
	"github.com/ktarila/go-web-boilerplate/internal/storage"
	"github.com/ktarila/go-web-boilerplate/internal/store"
	"github.com/ktarila/go-web-boilerplate/internal/tickets"
	"github.com/ktarila/go-web-boilerplate/internal/users"
	"github.com/ktarila/go-web-boilerplate/internal/workflow"
)

// App is every module.
type App struct {
	Config *config.Config
	DB     *postgres.DB

	// What any application needs.
	Audit    *audit.Log
	CMS      *cms.CMS
	Exports  *exports.Exports
	Files    *files.Files
	Jobs     *jobs.Queue
	Live     *live.Hub
	Mail     *mail.Outbox
	Notify   *notify.Notifier
	Settings *settings.Settings
	Users    *users.Users
	Metrics  *metrics.Metrics // nil unless they are sent

	// Features.
	Tickets *tickets.Tickets
	// make feature adds a field above this line.
}

// Tables is what each module says of its tables: who hears of a change as it
// happens, and what the audit log calls them. Add a module's here.
func Tables() []domain.Table {
	return slices.Concat(
		users.Tables,
		tickets.Tables,
		cms.Tables,
		settings.Tables,
		jobs.Tables,
		mail.Tables,
		notify.Tables,
		exports.Tables,
		audit.Tables,
		// make feature adds tables above this line.
	)
}

// Workflows is every workflow in the app. Add a module's here.
func Workflows() []workflow.Any { return []workflow.Any{tickets.Flow()} }

// Open connects to the database and puts the modules together. Nothing runs
// in the background until Work or Listen.
func Open(ctx context.Context, cfg *config.Config, logger *slog.Logger) (*App, error) {
	bucket, err := storage.New(cfg.S3)
	if err != nil {
		return nil, err
	}
	return OpenWith(ctx, cfg, logger, bucket)
}

// OpenWith is Open with files kept in bucket, for a test to give its own.
// To add a feature: make it below, then give its settings, exports and jobs
// to the lists that follow.
func OpenWith(
	ctx context.Context,
	cfg *config.Config,
	logger *slog.Logger,
	bucket storage.Store,
) (*App, error) {
	for _, w := range Workflows() {
		if err := w.Check(); err != nil {
			return nil, err
		}
	}
	db, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	a := &App{
		Config: cfg,
		DB:     db,
		Audit:  audit.New(db, Tables()),
		Files:  files.New(db, bucket),
		Jobs:   jobs.New(db, logger),
		Live:   live.New(cfg.DatabaseURL, logger, Tables()),
		Mail:   mail.New(db, logger, cfg.SMTP),
		Notify: notify.New(db, cfg.BaseURL),
	}
	a.Users = users.New(users.Deps{
		DB:      db,
		Logger:  logger,
		Tokens:  auth.NewTokens(cfg.Secret),
		BaseURL: cfg.BaseURL,
	})
	a.CMS = cms.New(db, a.Files)
	a.Exports = exports.New(db, a.Files, a.Notify, a.Users.ActorFor)
	a.Tickets = tickets.New(db, a.Notify)
	// make feature adds a module above this line.

	a.Settings = settings.New(
		db,
		settings.General,
		mail.Settings,
		notify.Settings,
		tickets.Settings,
	)

	a.Exports.Add(a.Users.Exports()...)
	a.Exports.Add(a.Tickets.Exports()...)

	a.Exports.RegisterJobs(a.Jobs)
	a.Tickets.RegisterJobs(a.Jobs)
	a.Jobs.Nightly("housekeeping", "Housekeeping", 3, a.housekeeping)
	return a, nil
}

// Close releases the database.
func (a *App) Close() { a.DB.Close() }

// Work does the jobs and sends the emails until ctx ends. Any number of
// processes may do so at once: each job is taken by one of them.
func (a *App) Work(ctx context.Context) {
	var wg sync.WaitGroup
	wg.Go(func() { a.Jobs.Run(ctx) })
	wg.Go(func() { a.Mail.Run(ctx) })
	wg.Wait()
}

// Listen passes news of changes to this process's open pages until ctx ends.
// Every web server needs it; a worker does not.
func (a *App) Listen(ctx context.Context) { a.Live.Run(ctx) }

// keep is how long finished jobs and sent emails are kept. The audit log, and
// the list of impersonations, are kept for good.
const keep = 90 * 24 * time.Hour

func (a *App) housekeeping(ctx context.Context, job jobs.Running) (string, error) {
	actor, before := domain.Job(job.Kind), time.Now().Add(-keep)
	signIns, err := a.Users.Housekeep(ctx, actor)
	if err != nil {
		return "", err
	}
	old, err := a.Jobs.Housekeep(ctx, actor, before)
	if err != nil {
		return "", err
	}
	emails, err := a.Mail.Housekeep(ctx, actor, before)
	if err != nil {
		return "", err
	}
	swept, err := a.Files.Sweep(ctx, actor)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(
		"Removed %d old sign-ins, %d jobs, %d emails and %d abandoned files.",
		signIns,
		old,
		emails,
		swept,
	), nil
}

// Public is what anyone may know about the app.
type Public struct {
	Name         string `json:"name"`
	ContactEmail string `json:"contactEmail"`
	ContactPhone string `json:"contactPhone"`
}

// Public is what anyone may know about the app.
func (a *App) Public(ctx context.Context) (p Public, err error) {
	err = a.DB.Read(ctx, func(q *store.Queries) error {
		if ctx, err = settings.Together(ctx, q); err != nil {
			return err
		}
		if p.Name, err = settings.AppName.Get(ctx, q); err != nil {
			return err
		}
		if p.ContactEmail, err = settings.ContactEmail.Get(ctx, q); err != nil {
			return err
		}
		p.ContactPhone, err = settings.ContactPhone.Get(ctx, q)
		return err
	})
	return p, err
}
