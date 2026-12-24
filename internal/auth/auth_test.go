package auth_test

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/ktarila/go-web-boilerplate/internal/auth"
)

func TestTokens(t *testing.T) {
	ours := auth.NewTokens(strings.Repeat("a", 32))
	good, _, err := ours.Issue("session-1")
	if err != nil {
		t.Fatal(err)
	}
	if id, _, err := ours.Verify(good); err != nil || id != "session-1" {
		t.Errorf("%q %v", id, err)
	}
	sign := func(m jwt.SigningMethod, key any, c jwt.RegisteredClaims) string {
		s, err := jwt.NewWithClaims(m, c).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	soon, past := jwt.NewNumericDate(time.Now().Add(time.Hour)),
		jwt.NewNumericDate(time.Now().Add(-time.Hour))
	secret := []byte(strings.Repeat("a", 32))
	for what, token := range map[string]string{
		"expired": sign(jwt.SigningMethodHS256, secret, jwt.RegisteredClaims{
			ID:        "x",
			ExpiresAt: past,
		}),
		"never expires": sign(jwt.SigningMethodHS256, secret, jwt.RegisteredClaims{ID: "x"}),
		"no session": sign(jwt.SigningMethodHS256, secret, jwt.RegisteredClaims{
			ExpiresAt: soon,
		}),
		"another secret": sign(
			jwt.SigningMethodHS256,
			[]byte(strings.Repeat("b", 32)),
			jwt.RegisteredClaims{ID: "x", ExpiresAt: soon},
		),
		"another method": sign(jwt.SigningMethodHS512, secret, jwt.RegisteredClaims{
			ID:        "x",
			ExpiresAt: soon,
		}),
		"unsigned": sign(
			jwt.SigningMethodNone,
			jwt.UnsafeAllowNoneSignatureType,
			jwt.RegisteredClaims{ID: "x", ExpiresAt: soon},
		),
		"not a token":      "hello",
		"nothing":          "",
		"a signature gone": good[:strings.LastIndex(good, ".")+1],
	} {
		if _, _, err := ours.Verify(token); err == nil {
			t.Errorf("%s: accepted", what)
		}
	}
}

func TestPasswords(t *testing.T) {
	for password, good := range map[string]bool{
		"123456789":             false,
		"1234567890":            true,
		strings.Repeat("x", 72): true,
		strings.Repeat("x", 73): false,
		"₦₦₦₦₦₦₦₦₦₦":            true,
	} {
		if got := auth.CheckPassword(password) == ""; got != good {
			t.Errorf("%q: allowed = %v", password, got)
		}
	}
	h, err := auth.HashPassword("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if !auth.VerifyPassword(&h, "correct horse") ||
		auth.VerifyPassword(&h, "wrong") ||
		auth.VerifyPassword(nil, "correct horse") ||
		auth.VerifyPassword(nil, "") {
		t.Error("the wrong passwords are accepted")
	}
}
