// Package mail sends email. Enqueue saves one in the same transaction as the
// change it is about, so nobody is told of a change that was never saved, or
// missed because the mail server was down. A worker sends it.
package mail

import (
	"context"
	"errors"
	"log/slog"
	"net/mail"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/config"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/jobs"
	"github.com/ktarila/go-web-boilerplate/internal/postgres"
	"github.com/ktarila/go-web-boilerplate/internal/settings"
	"github.com/ktarila/go-web-boilerplate/internal/store"
	"github.com/ktarila/go-web-boilerplate/internal/tracing"
)

var (
	senderName = settings.Text(
		settings.Definition{
			Key:   "email.sender_name",
			Area:  "Email",
			Label: "Sender name",
			Help:  "Who emails appear to come from. The address is set on the server.",
			Min:   1,
			Max:   60,
		},
		"Boilerplate",
	)
	replyTo = settings.Text(
		settings.Definition{
			Key:   "email.reply_to",
			Area:  "Email",
			Label: "Reply-to address",
			Help:  "Where replies go. Empty means the sending address.",
			Kind:  settings.KindEmail,
		},
		"",
	)
	footer = settings.Text(
		settings.Definition{
			Key:   "email.footer",
			Area:  "Email",
			Label: "Footer",
			Help:  "The last line of every email.",
		},
		"",
	)
)

// Settings lists this module's settings.
var Settings = []settings.Setting{senderName, replyTo, footer}

// Enqueue adds an email to the caller's transaction.
func Enqueue(ctx context.Context, q *store.Queries, to string, c Content) error {
	app, err := settings.AppName.Get(ctx, q)
	if err != nil {
		return err
	}
	foot, err := footer.Get(ctx, q)
	if err != nil {
		return err
	}
	html, err := c.html(app, foot)
	if err != nil {
		return err
	}
	view, err := c.forReading().html(app, foot)
	if err != nil {
		return err
	}
	tracing.Tell(ctx, "email", 1, func() tracing.Told {
		return tracing.Told{Title: c.Subject, To: []string{to}}
	})
	id := domain.NewID()
	tracing.Queued(ctx, "email", id)
	return q.InsertEmail(ctx, store.InsertEmailParams{
		ID:        id,
		ToAddress: to,
		Subject:   c.Subject,
		TextBody:  c.text(foot),
		HtmlBody:  html,
		ViewBody:  view,
	})
}

// Outbox is the emails waiting, sent and failed.
type Outbox struct {
	db     *postgres.DB
	logger *slog.Logger
	from   string
	sender sender
	onSend func(sent bool)
}

// Tables are the module's: who hears of a change, and their names in the audit log.
var Tables = []domain.Table{
	{Name: "emails", Label: "Email", Heard: domain.HeardBy(domain.RoleAdmin)},
}

// New sends through the configured mail server.
func New(db *postgres.DB, logger *slog.Logger, cfg config.SMTP) *Outbox {
	return &Outbox{
		db:     db,
		logger: logger,
		from:   cfg.From,
		sender: relay{cfg},
		onSend: func(bool) {},
	}
}

// OnSend has fn told of each email the mail server took or refused. Call it before
// Run.
func (o *Outbox) OnSend(fn func(sent bool)) { o.onSend = fn }

// Run sends emails until ctx ends.
func (o *Outbox) Run(ctx context.Context) { jobs.Poll(ctx, o.logger, 2*time.Second, o.SendNext) }

// SendNext sends the next email due, and reports whether there was one. A
// mail server's refusal is not an error here: it is recorded, and tried again.
func (o *Outbox) SendNext(ctx context.Context) (bool, error) {
	more, err := o.deliver(ctx)
	var refused *undelivered
	if errors.As(err, &refused) {
		o.logger.WarnContext(refused.traced, "email not sent", "error", refused.error)
		return true, nil
	}
	return more, err
}

// undelivered is a mail server's refusal. traced is the context of the try, for the log.
type undelivered struct {
	error
	traced context.Context
}

func (o *Outbox) deliver(ctx context.Context) (bool, error) {
	var e store.Email
	var name, reply string
	quiet := tracing.Quiet(ctx) // only the sending itself is in a trace
	err := o.db.InTx(quiet, domain.Job("email"), func(q *store.Queries) (err error) {
		if name, err = senderName.Get(quiet, q); err != nil {
			return err
		}
		if reply, err = replyTo.Get(quiet, q); err != nil {
			return err
		}
		e, err = q.ClaimEmail(quiet)
		return err
	})
	if errors.Is(err, domain.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	from := o.from
	if a, err := mail.ParseAddress(from); err == nil {
		from = (&mail.Address{Name: name, Address: a.Address}).String()
	}
	traced, done := tracing.Job(ctx, "email", e.ID, int(e.Attempts))
	calling, answered := tracing.Call(traced, "mail server")
	sendErr := o.sender.send(calling, message{
		From:    from,
		ReplyTo: reply,
		To:      e.ToAddress,
		Subject: e.Subject,
		Text:    e.TextBody,
		HTML:    e.HtmlBody,
	})
	answered(sendErr)
	done(sendErr)
	o.onSend(sendErr == nil)
	err = o.db.InTx(quiet, domain.Job("email"), func(q *store.Queries) error {
		if sendErr != nil {
			return q.FailEmail(quiet, store.FailEmailParams{ID: e.ID, LastError: sendErr.Error()})
		}
		return q.SetEmailSent(quiet, e.ID)
	})
	if err == nil && sendErr != nil {
		err = &undelivered{sendErr, traced}
	}
	return true, err
}

// Opened is an email with what it said.
type Opened struct {
	Email
	// HTML is the message as a page of its own, with private links left out.
	// Empty for an email from before copies were kept.
	HTML string `json:"html"`
}

// Email is an email as the list shows it.
type Email struct {
	ID          string     `json:"id"`
	To          string     `json:"to"`
	Subject     string     `json:"subject"`
	Status      string     `json:"status" enum:"queued,sent,failed"`
	Attempts    int        `json:"attempts"`
	MaxAttempts int        `json:"maxAttempts"`
	LastError   string     `json:"lastError"`
	CreatedAt   time.Time  `json:"createdAt"`
	SentAt      *time.Time `json:"sentAt"`
}

// Search narrows the list. An empty field does not.
type Search struct {
	Text   string `query:"search"`
	Status string `query:"status" enum:"queued,sent,failed"`
	domain.Paging
}

// ValidAddress reports whether s is a plain email address.
func ValidAddress(s string) bool {
	a, err := mail.ParseAddress(s)
	return err == nil && a.Address == s && len(s) <= 254
}

// Flush sends everything due now, and reports the first failure.
func (o *Outbox) Flush(ctx context.Context) error {
	for {
		more, err := o.deliver(ctx)
		if err != nil || !more {
			return err
		}
	}
}
