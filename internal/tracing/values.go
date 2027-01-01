package tracing

import (
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Hidden is shown in place of a secret.
const Hidden = "(hidden)"

var secret = regexp.MustCompile(
	`(?i)passw|secret|token|signature|hash|api_?key|credential|recovery|verifier|nonce`,
)

// Secret is whether the value of this name is never shown, such as a password or a token.
func Secret(name string) bool { return secret.MatchString(name) }

// mostValue is how much of a value of a query is shown.
const mostValue = 200

// values is the values of a query as the toolbar shows them, in the order of $1, $2 and so on.
func values(sql string, args []any) []string {
	columns := columnsOf(sql)
	out := make([]string, 0, len(args))
	for i, a := range args {
		name := columns[i+1]
		// The text of an email may have a link that signs somebody in.
		if Secret(name) || strings.HasSuffix(name, "_body") {
			out = append(out, Hidden)
			continue
		}
		s := valueOf(a)
		if cut := []rune(s); len(cut) > mostValue {
			s = string(cut[:mostValue]) + "…"
		}
		out = append(out, s)
	}
	return out
}

func valueOf(a any) string {
	switch v := reflect.ValueOf(a); {
	case !v.IsValid() || v.Kind() == reflect.Pointer && v.IsNil():
		return "NULL"
	case v.Kind() == reflect.Slice && v.Type().Elem().Kind() == reflect.Uint8:
		if s := string(v.Bytes()); utf8.ValidString(s) {
			return s
		}
		return fmt.Sprintf("%d bytes", v.Len())
	case v.Kind() == reflect.Pointer:
		return fmt.Sprint(v.Elem().Interface())
	case v.Kind() == reflect.String && v.Len() == 0:
		return "''"
	default:
		return fmt.Sprint(a)
	}
}

var (
	compared = regexp.MustCompile(`(\w+)\s*(?:=|<>|!=|<=|>=|<|>)\s*(?:ANY\s*)?\(?\s*\$(\d+)`)
	inserted = regexp.MustCompile(`(?is)INSERT\s+INTO\s+\w+\s*\(([^)]*)\)\s*VALUES\s*\((.*)`)
	numbered = regexp.MustCompile(`\$(\d+)`)
)

// columnsOf is the column that each numbered value of a query is for, where the query says so:
// "email = $1", or its place in an INSERT.
func columnsOf(sql string) map[int]string {
	out := map[int]string{}
	set := func(number, column string) {
		if n, err := strconv.Atoi(number); err == nil && !Secret(out[n]) {
			out[n] = column
		}
	}
	for _, m := range compared.FindAllStringSubmatch(sql, -1) {
		set(m[2], m[1])
	}
	m := inserted.FindStringSubmatch(sql)
	if m == nil {
		return out
	}
	names := strings.Split(m[1], ",")
	for i, value := range parts(m[2]) {
		if i >= len(names) {
			break
		}
		for _, found := range numbered.FindAllStringSubmatch(value, -1) {
			set(found[1], strings.TrimSpace(names[i]))
		}
	}
	return out
}

// parts splits the inside of a bracket at its commas, up to the bracket that closes it.
func parts(s string) []string {
	var out []string
	depth, from := 0, 0
	for i, c := range s {
		switch {
		case c == '(':
			depth++
		case c == ')' && depth == 0:
			return append(out, s[from:i])
		case c == ')':
			depth--
		case c == ',' && depth == 0:
			out = append(out, s[from:i])
			from = i + 1
		}
	}
	return append(out, s[from:])
}
