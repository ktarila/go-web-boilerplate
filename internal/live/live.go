// Package live tells open browsers that something has changed. Postgres sends
// the news when the change commits (see app.announce in the migrations); Hub
// passes it on to whoever may know. It is only ever "this row of this table":
// the browser asks the API for the data, where every permission applies.
package live

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/postgres"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

// Event is one piece of news.
type Event struct {
	Topic string `json:"topic"` // the table
	ID    string `json:"id"`
}

// Reset means news may have been missed, so everything should be asked for again.
var Reset = Event{Topic: "reset"}

// everyone signed in, whatever their roles, even if they have none.
var everyone = []domain.Role{}

// Topics is who may hear of changes to each table. A table not here is
// heard of by nobody, so forgetting to decide keeps it private.
var Topics = map[string][]domain.Role{
	"users":     {domain.RoleAdmin},
	"sessions":  {domain.RoleAdmin},
	"jobs":      {domain.RoleAdmin},
	"emails":    {domain.RoleAdmin},
	"audit_log": {domain.RoleAdmin},
	"settings":  everyone,
	// Which ticket changed, not what it says: a page asks for that, and a voter answers.
	"tickets":        everyone,
	"ticket_replies": everyone,
	"ping":           everyone,
}

// hears is the event as the actor should have it; false if they should not.
func hears(a domain.Actor, e Event) (Event, bool) {
	// Anyone hears that their own account has changed.
	if e.Topic == "users" && e.ID == a.UserID {
		return Event{Topic: "me"}, true
	}
	// A notification, or a spreadsheet being made, is heard by the person it is for, and nobody else.
	if e.Topic == "notifications" || e.Topic == "exports" {
		return Event{Topic: e.Topic}, a.UserID != "" && e.ID == a.UserID
	}
	may, decided := Topics[e.Topic]
	return e, e == Reset || (decided && (len(may) == 0 || a.HasAny(may)))
}

// Hub passes news from the database to the browsers.
type Hub struct {
	url    string
	logger *slog.Logger

	mu     sync.Mutex
	closed bool
	subs   map[*Subscription]struct{}
}

// New makes a hub that listens on its own connection to url.
func New(url string, logger *slog.Logger) *Hub {
	return &Hub{url: url, logger: logger, subs: map[*Subscription]struct{}{}}
}

// Subscription is one browser's.
type Subscription struct {
	hub   *Hub
	actor domain.Actor
	c     chan Event
}

// Subscribe starts sending the actor news. Close it when done.
func (h *Hub) Subscribe(a domain.Actor) *Subscription {
	s := &Subscription{hub: h, actor: a, c: make(chan Event, 64)}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		close(s.c)
	} else {
		h.subs[s] = struct{}{}
	}
	return s
}

// Events is the news. It closes when the server stops, or if the reader falls
// too far behind; either way the browser reconnects and asks for everything.
func (s *Subscription) Events() <-chan Event { return s.c }

// Close stops the news.
func (s *Subscription) Close() {
	s.hub.mu.Lock()
	defer s.hub.mu.Unlock()
	s.hub.drop(s)
}

func (h *Hub) drop(s *Subscription) {
	if _, ok := h.subs[s]; ok {
		delete(h.subs, s)
		close(s.c)
	}
}

// Close ends every subscription, so the server can stop.
func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.closed = true
	for s := range h.subs {
		h.drop(s)
	}
}

func (h *Hub) publish(e Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for s := range h.subs {
		out, ok := hears(s.actor, e)
		if !ok {
			continue
		}
		select {
		case s.c <- out:
		default:
			h.drop(s)
		}
	}
}

// Run listens until ctx ends, reconnecting whenever the connection is lost.
func (h *Hub) Run(ctx context.Context) {
	for ctx.Err() == nil {
		if err := h.listen(ctx); err != nil && ctx.Err() == nil {
			h.logger.Warn("live updates: connection lost; reconnecting", "error", err)
			select {
			case <-ctx.Done():
			case <-time.After(2 * time.Second):
			}
		}
	}
}

func (h *Hub) listen(ctx context.Context) error {
	conn, err := pgx.Connect(ctx, h.url)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close(context.WithoutCancel(ctx)) }()
	if _, err := conn.Exec(ctx, "LISTEN live"); err != nil {
		return err
	}
	h.publish(Reset) // whatever happened before this was not heard
	for {
		n, err := conn.WaitForNotification(ctx)
		if err != nil {
			return err
		}
		var e Event
		if json.Unmarshal([]byte(n.Payload), &e) == nil {
			h.publish(e)
		}
	}
}

// Ping sends everyone signed in a test, for `app live:ping`.
func Ping(ctx context.Context, db *postgres.DB, actor domain.Actor) error {
	return db.InTx(ctx, actor, func(q *store.Queries) error {
		return q.Announce(ctx, store.AnnounceParams{Topic: "ping"})
	})
}
