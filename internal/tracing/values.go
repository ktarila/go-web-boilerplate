package tracing

import (
	"fmt"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"unicode/utf8"
)

// Hidden is shown in place of a secret.
const Hidden = "(hidden)"

var secret = regexp.MustCompile(
	`(?i)passw|secret|token|signature|hash|api_?key|credential|recovery|verifier|nonce`,
)

// Column is a column of a table that the audit log records, and whether the log hides its value.
type Column struct {
	Table, Name string
	Hidden      bool
}

// private is what HideColumns was told: the hidden columns of each table, and the names that are
// hidden in every table that has them.
type private struct {
	of         map[string]map[string]bool
	everywhere map[string]bool
}

var hidden atomic.Pointer[private]

// HideColumns has the toolbar hide what the audit log does, so that a column is called private
// in one place: where its table's app.audit trigger is made.
func HideColumns(columns []Column) {
	p := private{map[string]map[string]bool{}, map[string]bool{}}
	shown := map[string]bool{}
	for _, c := range columns {
		name := plain(c.Name)
		if !c.Hidden {
			shown[name] = true
			continue
		}
		if p.of[c.Table] == nil {
			p.of[c.Table] = map[string]bool{}
		}
		p.of[c.Table][name] = true
		p.everywhere[name] = true
	}
	for name := range shown {
		delete(p.everywhere, name)
	}
	hidden.Store(&p)
}

// plain is a name without its case and its underscores: one is verdict_comment in the database
// and verdictComment in JSON.
func plain(name string) string { return strings.ToLower(strings.ReplaceAll(name, "_", "")) }

// Secret is whether the value of this name is never shown, such as a password or a token. A name
// that one table hides and another shows, such as title, is hidden only in the queries of the
// first: nothing says which table a field of a request is for.
func Secret(name string) bool {
	if secret.MatchString(name) {
		return true
	}
	p := hidden.Load()
	return p != nil && p.everywhere[plain(name)]
}

var tables = regexp.MustCompile(`(?i)\b(?:FROM|JOIN|INTO|UPDATE|USING)\s+(\w+)`)

// privateIn is the columns hidden by the tables that a query names.
func privateIn(sql string) map[string]bool {
	p := hidden.Load()
	if p == nil {
		return nil
	}
	out := map[string]bool{}
	for _, m := range tables.FindAllStringSubmatch(sql, -1) {
		maps.Copy(out, p.of[strings.ToLower(m[1])])
	}
	return out
}

// mostValue is how much of a value of a query is shown.
const mostValue = 200

// values is the values of a query as the toolbar shows them, in the order of $1, $2 and so on.
func values(sql string, args []any) []string {
	columns, private := columnsOf(sql), privateIn(sql)
	out := make([]string, 0, len(args))
	for i, a := range args {
		name := columns[i+1]
		// The text of an email may have a link that signs somebody in.
		if Secret(name) || private[plain(name)] || strings.HasSuffix(name, "_body") {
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

// inPlan is a value as a plan shows it: 'text', or a number after a comparison.
var inPlan = regexp.MustCompile(`'(?:[^']|\'\')*\'|([=<>] )-?\d+(?:\.\d+)?`)

// PlanWithoutSecrets is the plan of a query, whose text has the query's values in it. All of
// them are left out if the toolbar hides any, since a plan does not say which is which.
func PlanWithoutSecrets(plan, sql string, args []any) string {
	if !slices.Contains(values(sql, args), Hidden) {
		return plan
	}
	return inPlan.ReplaceAllString(plan, "${1}"+Hidden)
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
