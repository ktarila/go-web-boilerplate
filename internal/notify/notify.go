// Package notify is the one place that tells people things: it saves a
// notification for the bell in the top bar, which opens pages announce at
// once, and emails the same words, unless the setting says not to.
//
// A module calls Send inside its own transaction, so nobody is told of
// something that did not happen, and every notification looks alike.
package notify

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/mail"
	"github.com/ktarila/go-web-boilerplate/internal/postgres"
	"github.com/ktarila/go-web-boilerplate/internal/settings"
	"github.com/ktarila/go-web-boilerplate/internal/store"
	"github.com/ktarila/go-web-boilerplate/internal/tracing"
)

var emailToo = settings.Bool(
	settings.Definition{
		Key:   "notifications.email",
		Area:  "Notifications",
		Label: "Email each notification",
		Help:  "Everyone is also told in the app. Turn this off to tell people only there.",
	},
	true,
)

// Settings lists this module's settings.
var Settings = []settings.Setting{emailToo}

// Notifier tells people things.
type Notifier struct {
	db      *postgres.DB
	baseURL string
}

// Tables are the module's. A notification is heard of by the person it is for, and nobody else.
var Tables = []domain.Table{{Name: "notifications", Heard: domain.Nobody.AndOwner("notifications")}}

// New makes the notifier. baseURL is where the app is, for links in emails.
func New(db *postgres.DB, baseURL string) *Notifier { return &Notifier{db: db, baseURL: baseURL} }

// Message is what people are told.
type Message struct {
	// Kind groups notifications, such as "export".
	Kind string
	// Title is a short line: the bell's headline and the email's subject.
	Title string
	// Body is the rest. A blank line starts a new paragraph in the email.
	Body string
	// Link is a path in the app, such as /admin/users, or empty.
	Link string
	// NoEmail keeps it to the app, whatever the setting.
	NoEmail bool
}

// Send tells each of the users, within the caller's transaction. A user who is
// not active, or is listed twice, is passed over.
func (n *Notifier) Send(ctx context.Context, q *store.Queries, users []string, m Message) error {
	if len(users) == 0 {
		return nil
	}
	people, err := q.ListRecipients(ctx, users)
	if err != nil {
		return err
	}
	// Each email reads settings too.
	if ctx, err = settings.Together(ctx, q); err != nil {
		return err
	}
	email, err := emailToo.Get(ctx, q)
	if err != nil {
		return err
	}
	tracing.Tell(ctx, "app", len(people), func() tracing.Told {
		return told(people, len(users), email, m)
	})
	for _, p := range people {
		if err := q.InsertNotification(ctx, store.InsertNotificationParams{
			ID:     domain.NewID(),
			UserID: p.ID,
			Kind:   m.Kind,
			Title:  m.Title,
			Body:   m.Body,
			Link:   m.Link,
		}); err != nil {
			return err
		}
		if !email || m.NoEmail {
			continue
		}
		c := mail.Content{
			Subject:    m.Title,
			Heading:    m.Title,
			Paragraphs: []string{"Hello " + p.Name + "."},
		}
		for _, para := range strings.Split(m.Body, "\n\n") {
			if para = strings.TrimSpace(para); para != "" {
				c.Paragraphs = append(c.Paragraphs, para)
			}
		}
		if m.Link != "" {
			c.Action = &mail.Action{Label: "Open it", URL: n.baseURL + m.Link}
		}
		if err := mail.Enqueue(ctx, q, p.Email, c); err != nil {
			return err
		}
	}
	return nil
}

// told is what the Dev toolbar shows of a message.
func told(people []store.ListRecipientsRow, asked int, email bool, m Message) tracing.Told {
	out := tracing.Told{Title: m.Title, Link: m.Link, To: []string{}}
	for _, p := range people {
		out.To = append(out.To, p.Name+" <"+p.Email+">")
	}
	if n := asked - len(people); n > 0 {
		out.Note = fmt.Sprintf("%d passed over: not active, or listed twice. ", n)
	}
	switch {
	case m.NoEmail:
		out.Note += "Not emailed: this message is only for the app."
	case !email:
		out.Note += "Not emailed: the setting “" + emailToo.Label + "” is off."
	}
	return out
}

// WithRole is the ids of the active users who hold the role.
func WithRole(ctx context.Context, q *store.Queries, role domain.Role) ([]string, error) {
	return q.ListUserIDsWithRole(ctx, string(role))
}

// Notification is a notification, as the person sees it.
type Notification struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Link      string    `json:"link"`
	CreatedAt time.Time `json:"createdAt"`
	Read      bool      `json:"read"`
}

// LinkOpened is a page the person has opened, by its path.
type LinkOpened struct {
	Link string `json:"link"`
}

// Inbox is a person's latest notifications.
type Inbox struct {
	// Unread is how many have not been read, however many are listed.
	Unread int64          `json:"unread"`
	Items  []Notification `json:"items"`
}

// Latest is how many notifications the inbox lists.
const Latest = 30

// Inbox lists the signed-in person's notifications, newest first.
func (n *Notifier) Inbox(ctx context.Context, actor domain.Actor) (out Inbox, err error) {
	if actor.UserID == "" {
		return out, domain.ErrForbidden
	}
	out.Items = []Notification{}
	err = n.db.Read(ctx, func(q *store.Queries) error {
		rows, err := q.ListNotifications(ctx, store.ListNotificationsParams{
			UserID: actor.UserID,
			Lim:    Latest,
		})
		if err != nil {
			return err
		}
		for _, r := range rows {
			out.Items = append(out.Items, Notification{
				ID:        r.ID,
				Kind:      r.Kind,
				Title:     r.Title,
				Body:      r.Body,
				Link:      r.Link,
				CreatedAt: r.CreatedAt,
				Read:      r.ReadAt != nil,
			})
		}
		out.Unread, err = q.CountUnreadNotifications(ctx, actor.UserID)
		return err
	})
	return out, err
}

// Read marks one of the person's notifications read.
func (n *Notifier) Read(ctx context.Context, actor domain.Actor, id string) error {
	if actor.UserID == "" {
		return domain.ErrForbidden
	}
	if !domain.IsID(id) {
		return domain.ErrNotFound
	}
	return n.db.InTx(ctx, actor, func(q *store.Queries) error {
		_, err := q.ReadNotification(ctx, store.ReadNotificationParams{
			ID:     id,
			UserID: actor.UserID,
		})
		return err
	})
}

// ReadAll marks all of the person's notifications read.
func (n *Notifier) ReadAll(ctx context.Context, actor domain.Actor) error {
	if actor.UserID == "" {
		return domain.ErrForbidden
	}
	return n.db.InTx(ctx, actor, func(q *store.Queries) error {
		return q.ReadAllNotifications(ctx, actor.UserID)
	})
}

// Page lists the person's notifications a page at a time, newest first: all of
// them, or only those not read.
func (n *Notifier) Page(
	ctx context.Context,
	actor domain.Actor,
	unreadOnly bool,
	p domain.Paging,
) (out domain.Page[Notification], err error) {
	if actor.UserID == "" {
		return out, domain.ErrForbidden
	}
	var items []Notification
	var total int64
	err = n.db.Read(ctx, func(q *store.Queries) error {
		rows, err := q.ListNotificationsPage(ctx, store.ListNotificationsPageParams{
			UserID: actor.UserID,
			Unread: unreadOnly,
			Lim:    p.Limit(),
			Off:    p.Offset(),
		})
		for _, r := range rows {
			items = append(items, Notification{
				ID:        r.ID,
				Kind:      r.Kind,
				Title:     r.Title,
				Body:      r.Body,
				Link:      r.Link,
				CreatedAt: r.CreatedAt,
				Read:      r.ReadAt != nil,
			})
			total = r.Total
		}
		return err
	})
	return domain.NewPage(items, total, p), err
}

// ReadLink marks read the person's notifications that lead to a page, because
// they have opened it. link is the page's path, as a notification's link is
// without any query. Nothing to mark is not an error.
func (n *Notifier) ReadLink(ctx context.Context, actor domain.Actor, link string) error {
	if actor.UserID == "" {
		return domain.ErrForbidden
	}
	if link == "" || len(link) > 500 {
		return nil
	}
	return n.db.InTx(ctx, actor, func(q *store.Queries) error {
		_, err := q.ReadNotificationsOfLink(ctx, store.ReadNotificationsOfLinkParams{
			UserID: actor.UserID,
			Link:   link,
		})
		return err
	})
}

// Delete removes one of the person's notifications.
func (n *Notifier) Delete(ctx context.Context, actor domain.Actor, id string) error {
	if actor.UserID == "" {
		return domain.ErrForbidden
	}
	if !domain.IsID(id) {
		return domain.ErrNotFound
	}
	return n.db.InTx(ctx, actor, func(q *store.Queries) error {
		_, err := q.DeleteNotification(ctx, store.DeleteNotificationParams{
			ID:     id,
			UserID: actor.UserID,
		})
		return err
	})
}

// Clear removes the person's notifications: all of them, or only those read.
func (n *Notifier) Clear(ctx context.Context, actor domain.Actor, onlyRead bool) error {
	if actor.UserID == "" {
		return domain.ErrForbidden
	}
	return n.db.InTx(ctx, actor, func(q *store.Queries) error {
		_, err := q.DeleteNotificationsOf(ctx, store.DeleteNotificationsOfParams{
			UserID:   actor.UserID,
			OnlyRead: onlyRead,
		})
		return err
	})
}
