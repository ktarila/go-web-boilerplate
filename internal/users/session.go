package users

import (
	"context"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/audit"
	"github.com/ktarila/go-web-boilerplate/internal/auth"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

const (
	// idle is how long someone stays signed in without using the app. Each
	// refresh starts it again, so it must be longer than auth.AccessTTL. An open
	// tab refreshes by itself: frontend/src/auth/idle.ts ends the session there,
	// after the same time.
	idle = 30 * time.Minute
	// grace is how long a used refresh token still works, in seconds.
	grace = 30
)

// Grant is a sign-in: a token for the browser's memory, and a secret for its cookie.
type Grant struct {
	Token     string
	ExpiresAt time.Time
	Cookie    string
	CookieFor time.Duration
}

func (s *Users) grant(
	ctx context.Context,
	q *store.Queries,
	sessionID string,
) (g Grant, err error) {
	g.Cookie, g.CookieFor = auth.NewSecret(), idle
	err = q.InsertRefreshToken(ctx, store.InsertRefreshTokenParams{
		Hash:      auth.HashSecret(g.Cookie),
		SessionID: sessionID,
		ExpiresAt: time.Now().Add(idle),
	})
	if err != nil {
		return Grant{}, err
	}
	g.Token, g.ExpiresAt, err = s.Tokens.Issue(sessionID)
	return g, err
}

var errWrong = domain.Rule("That email and password do not match an account.")

// open starts a session.
func (s *Users) open(ctx context.Context, u store.User) (g Grant, err error) {
	err = s.DB.InTx(ctx, domain.Web(u.ID, nil), func(q *store.Queries) error {
		id := domain.NewID()
		if err := q.InsertSession(ctx, store.InsertSessionParams{ID: id, UserID: u.ID}); err != nil {
			return err
		}
		if err := q.SetUserSignedIn(ctx, u.ID); err != nil {
			return err
		}
		if err := audit.Note(ctx, q, "signed in", "users", u.ID, nil); err != nil {
			return err
		}
		g, err = s.grant(ctx, q, id)
		return err
	})
	return g, err
}

// Me is the person using the app.
type Me struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	// Roles includes those held by implication.
	Roles        []domain.Role `json:"roles"`
	HasPassword  bool          `json:"hasPassword"`
	Impersonator *string       `json:"impersonator"` // the admin's name, while impersonating
	// Can lists the operations (by operationId) the person's roles let them
	// call, so a page can leave out a link or button that would only be
	// refused. What a rule decides about one record is in that record's "can".
	Can []string `json:"can"`
}

// Impersonation is one time an admin acted as someone else.
type Impersonation struct {
	ID        string     `json:"id"`
	Admin     string     `json:"admin"`
	Person    string     `json:"person"`
	PersonID  string     `json:"personId"`
	StartedAt time.Time  `json:"startedAt"`
	EndedAt   *time.Time `json:"endedAt"`
}
