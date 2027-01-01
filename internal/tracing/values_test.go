package tracing

import (
	"slices"
	"testing"
)

func TestSecretsAreNotAmongTheValuesOfAQuery(t *testing.T) {
	var none *string
	for _, c := range []struct {
		sql  string
		args []any
		want []string
	}{
		{
			"SELECT * FROM users WHERE id = $1 AND ($2 = '' OR name ILIKE $2)",
			[]any{"7", ""},
			[]string{"7", "''"},
		},
		{
			"UPDATE users SET password_hash = $1, phone = $3 WHERE id = $2",
			[]any{"$argon2id$x", "7", none},
			[]string{Hidden, "7", "NULL"},
		},
		{
			"SELECT * FROM sessions WHERE token_hash = ANY ($1::bytea[])",
			[]any{"abc"},
			[]string{Hidden},
		},
		{
			"INSERT INTO emails (id, to_address, text_body, at) VALUES ($1, lower($2), $3, now())",
			[]any{"1", "ada@example.com", "Sign in at https://…"},
			[]string{"1", "ada@example.com", Hidden},
		},
		{
			"INSERT INTO sessions (at, user_id, token_hash)\nVALUES (coalesce(now(), $1), $2, $3)",
			[]any{[]byte{0xff, 0xfe}, 7, "abc"},
			[]string{"2 bytes", "7", Hidden},
		},
	} {
		if got := values(c.sql, c.args); !slices.Equal(got, c.want) {
			t.Errorf("%s: %q", c.sql, got)
		}
	}
}
