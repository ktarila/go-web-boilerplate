// Package auth is the mechanics of signing in: tokens and passwords. It knows
// nothing of users or the database; package users does.
package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// AccessTTL is how long an access token lasts.
const AccessTTL = 15 * time.Minute

// ErrInvalidToken is any token that will not do.
var ErrInvalidToken = errors.New("invalid access token")

// Tokens signs and checks access tokens.
type Tokens struct{ secret []byte }

// NewTokens takes the signing secret; config insists it is long enough.
func NewTokens(secret string) *Tokens { return &Tokens{[]byte(secret)} }

// Issue makes a token for a session. It carries nothing else: who the person
// is and what they may do is read afresh on each request.
func (t *Tokens) Issue(sessionID string) (token string, expires time.Time, err error) {
	now := time.Now()
	expires = now.Add(AccessTTL)
	token, err = jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		ID:        sessionID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(expires),
	}).SignedString(t.secret)
	return token, expires, err
}

// Verify returns the session a token is for, and when the token expires.
func (t *Tokens) Verify(token string) (sessionID string, expires time.Time, err error) {
	var c jwt.RegisteredClaims
	_, err = jwt.ParseWithClaims(
		token,
		&c,
		func(*jwt.Token) (any, error) { return t.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Name}),
		jwt.WithExpirationRequired(),
	)
	if err != nil || c.ID == "" {
		return "", time.Time{}, ErrInvalidToken
	}
	return c.ID, c.ExpiresAt.Time, nil
}
