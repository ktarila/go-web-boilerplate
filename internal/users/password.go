package users

import (
	"context"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/auth"
	"github.com/ktarila/go-web-boilerplate/internal/mail"
	"github.com/ktarila/go-web-boilerplate/internal/settings"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

const (
	resetFor   = time.Hour
	welcomeFor = 3 * 24 * time.Hour
)

// link makes an address that sets someone's password. The secret comes after
// a #, which browsers do not send, so it stays out of every server's log.
func (s *Users) link(
	ctx context.Context,
	q *store.Queries,
	userID string,
	lasts time.Duration,
) (string, error) {
	secret := auth.NewSecret()
	err := q.InsertPasswordLink(ctx, store.InsertPasswordLinkParams{
		Hash:      auth.HashSecret(secret),
		UserID:    userID,
		ExpiresAt: time.Now().Add(lasts),
	})
	return s.BaseURL + "/set-password#" + secret, err
}

func (s *Users) sendReset(ctx context.Context, q *store.Queries, u store.User, byAdmin bool) error {
	url, err := s.link(ctx, q, u.ID, resetFor)
	if err != nil {
		return err
	}
	why := "Someone asked to set the password for this account. If it was not you, ignore this email: nothing has changed."
	if byAdmin {
		why = "An administrator has sent you this link to set your password."
	}
	return mail.Enqueue(ctx, q, u.Email, mail.Content{
		Subject:    "Set your password",
		Heading:    "Set your password",
		Paragraphs: []string{"Hello " + u.Name + ".", why},
		Action:     &mail.Action{Label: "Set password", URL: url, Private: true},
		Closing:    []string{"The link works once, within the next hour."},
	})
}

func (s *Users) sendWelcome(ctx context.Context, q *store.Queries, id, email, name string) error {
	app, err := settings.AppName.Get(ctx, q)
	if err != nil {
		return err
	}
	url, err := s.link(ctx, q, id, welcomeFor)
	if err != nil {
		return err
	}
	return mail.Enqueue(ctx, q, email, mail.Content{
		Subject: "Your " + app + " account",
		Heading: "You have an account",
		Paragraphs: []string{
			"Hello " + name + ".",
			"You can now use " + app + ". Set a password to sign in.",
		},
		Action: &mail.Action{Label: "Set password", URL: url, Private: true},
		Closing: []string{
			"The link works once, within the next three days. After that, use Forgot password at " +
				s.BaseURL + "/login.",
		},
	})
}

// savePassword ends every session but keep.
func savePassword(ctx context.Context, q *store.Queries, userID, password, keep string) error {
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	if err := q.SetUserPassword(ctx, store.SetUserPasswordParams{ID: userID, PasswordHash: hash}); err != nil {
		return err
	}
	if err := q.DeleteUserPasswordLinks(ctx, userID); err != nil {
		return err
	}
	return q.EndUserSessions(ctx, store.EndUserSessionsParams{UserID: userID, Keep: keep})
}
