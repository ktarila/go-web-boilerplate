package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

// NewSecret is a random value nobody can guess, for a cookie or an emailed
// link. Only its HashSecret is stored.
func NewSecret() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b) // never fails
	return base64.RawURLEncoding.EncodeToString(b)
}

// HashSecret hashes a NewSecret. A fast hash will do: unlike a password, it
// is too random to guess.
func HashSecret(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

// MinPassword is the fewest characters a password may have.
const MinPassword = 10

// CheckPassword says what is wrong with a new password, or "".
func CheckPassword(password string) string {
	switch {
	case utf8.RuneCountInString(password) < MinPassword:
		return fmt.Sprintf("Use at least %d characters.", MinPassword)
	case len(password) > 72: // bcrypt's limit
		return "Use a shorter password."
	}
	return ""
}

// Cost is how hard a password is to check, and so to guess. Tests lower it.
var Cost = bcrypt.DefaultCost

// HashPassword hashes a password for storage.
func HashPassword(password string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(password), Cost)
	return string(h), err
}

// absent is a hash to check against when there is no account, so that
// answering takes as long as when there is one.
var absent, _ = HashPassword(NewSecret())

// VerifyPassword reports whether password matches hash; nil never does.
func VerifyPassword(hash *string, password string) bool {
	if hash == nil {
		_ = bcrypt.CompareHashAndPassword([]byte(absent), []byte(password))
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(*hash), []byte(password)) == nil
}
