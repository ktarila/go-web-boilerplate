package scaffold

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
)

// field is a Field with what the templates ask about it.
type field struct {
	Field
	Go   string
	JSON string
}

// Path is the field in an address.
func (x field) Path() string { return strings.ReplaceAll(x.Name, "_", "-") }

// Optional reports whether a field may be left out.
func (x field) Optional() bool { return x.Required != nil && !*x.Required }

// Is reports whether a field is of a kind, given as it is in a spec.
func (x field) Is(t string) bool { return x.Type == Type(t) }

// Sortable reports whether a list makes sense in the field's order.
func (x field) Sortable() bool {
	return slices.Contains([]Type{Text, Whole, Decimal, Date}, x.Type)
}

// LowerLabel is the label inside a sentence.
func (x field) LowerLabel() string { return strings.ToLower(x.Label) }

// Column is the column's type in the migration.
func (x field) Column() string {
	null := " NOT NULL"
	if x.Optional() {
		null = ""
	}
	between := fmt.Sprintf(" CHECK (%s BETWEEN %s AND %s)", x.Name, x.Least, x.Most)
	switch x.Type {
	case Whole:
		return "bigint" + null + between
	case Decimal:
		return fmt.Sprintf("numeric(%d, %d)", 15+x.Places, x.Places) + null + between
	case YesNo:
		return "boolean NOT NULL"
	case Date:
		return "date" + null
	case Files:
		return "jsonb NOT NULL DEFAULT '[]'"
	case Chosen:
		return "text NOT NULL CHECK (" + x.Name + " IN (" + quoted(x.values(), "'") + "))"
	}
	if x.Optional() {
		return "text NOT NULL DEFAULT ''"
	}
	return "text NOT NULL CHECK (" + x.Name + " <> '')"
}

func quoted(all []string, quote string) string {
	out := make([]string, len(all))
	for i, v := range all {
		out[i] = quote + v + quote
	}
	return strings.Join(out, ", ")
}

// values are what may be chosen; "" is one when the field may be left out.
func (x field) values() []string {
	var out []string
	if x.Optional() {
		out = append(out, "")
	}
	for _, c := range x.Choices {
		out = append(out, c.Value)
	}
	return out
}

// Enum is the values as an enum tag holds them.
func (x field) Enum() string { return strings.Join(x.values(), ",") }

// FilterEnum is the values a list can be narrowed to.
func (x field) FilterEnum() string { return strings.TrimPrefix(x.Enum(), ",") }

// ChoicesInGo is the values in a Go list.
func (x field) ChoicesInGo() string {
	return strings.TrimPrefix(quoted(x.values(), `"`), `"", `)
}

// Type in the API: a number is exact text, and a date is a day.
func (x field) InGo() string {
	switch x.Type {
	case Whole:
		if x.Optional() {
			return "*int64"
		}
		return "int64"
	case YesNo:
		return "bool"
	case Files:
		return "[]files.File"
	}
	return "string"
}

// TypedInGo is the field in the form that adds one, which may leave a number out,
// and has the ids of files that were uploaded.
func (x field) TypedInGo() string {
	if x.Type == Files {
		return "[]string"
	}
	if x.Type == Whole {
		return "*int64"
	}
	return x.InGo()
}

// Rules are the checks on what is typed.
func (x field) Rules() string {
	var rules []string
	if !x.Optional() {
		rules = append(rules, "validate.Required")
	}
	switch x.Type {
	case Decimal:
		rules = append(
			rules,
			fmt.Sprintf("validate.Decimal(%d)", x.Places),
			fmt.Sprintf("validate.Least(%q)", x.Least),
			fmt.Sprintf("validate.Most(%q)", x.Most),
		)
	case Date:
		rules = append(rules, "validate.Day")
	case Chosen:
		rules = append(rules, "validate.OneOf("+x.Go+"Choices...)")
	default:
		rules = append(rules, fmt.Sprintf("validate.Max(%d)", x.Max))
	}
	return strings.Join(rules, ", ")
}

// Shown is a row's field as the API sends it.
func (x field) Shown(row string) string {
	value := row + "." + x.Go
	switch {
	case x.Type == Decimal && x.Optional():
		return fmt.Sprintf("decimalText(%s, %d)", value, x.Places)
	case x.Type == Decimal:
		return fmt.Sprintf("%s.StringFixed(%d)", value, x.Places)
	case x.Type == Date && x.Optional():
		return "dayText(" + value + ")"
	case x.Type == Date:
		return value + ".Format(time.DateOnly)"
	case x.Type == Files:
		return "files.Kept(" + value + ")"
	}
	return value
}

// Saved is what was typed as the database keeps it, once it has been checked.
func (x field) Saved(form string) string {
	value, required := form+"."+x.Go, "*"
	if x.Optional() {
		required = ""
	}
	switch x.Type {
	case Whole:
		return required + value
	case Decimal:
		return required + "validate.DecimalOf(" + value + ")"
	case Date:
		return required + "validate.DayOf(" + value + ")"
	case Files:
		return "kept" + x.Go
	}
	return value
}

// Example is a value that passes, for the tests, as text. n tells two apart.
func (x field) Example(n int) string {
	switch x.Type {
	case Whole:
		return x.Least
	case Decimal:
		return decimal.RequireFromString(x.Least).StringFixed(int32(x.Places))
	case YesNo:
		return "true"
	case Date:
		return "2026-12-31"
	case Chosen:
		return x.Choices[min(n, len(x.Choices))-1].Value
	}
	if text := fmt.Sprintf("Example %d", n); len(text) <= x.Max {
		return text
	}
	return strconv.Itoa(n)
}

// ExampleInGo is Example as Go writes it in the form.
func (x field) ExampleInGo(n int) string {
	switch x.Type {
	case Whole:
		return "new(int64(" + x.Example(n) + "))"
	case YesNo:
		return x.Example(n)
	}
	return strconv.Quote(x.Example(n))
}

// ExampleInJSON is Example as a request holds it.
func (x field) ExampleInJSON(n int) string {
	if x.Type == Whole || x.Type == YesNo {
		return x.Example(n)
	}
	return strconv.Quote(x.Example(n))
}

// ExampleLabel is what is clicked to choose Example(1).
func (x field) ExampleLabel() string { return x.Choices[0].Label }

// Bad are values that are refused, as Go writes them in the form.
func (x field) Bad() []string {
	switch x.Type {
	case Whole:
		return []string{"new(int64(" + x.Least + " - 1))", "new(int64(" + x.Most + " + 1))"}
	case Decimal:
		least, most := decimal.RequireFromString(x.Least), decimal.RequireFromString(x.Most)
		step := decimal.New(1, -int32(x.Places))
		return []string{
			`"cheap"`,
			strconv.Quote(least.Sub(step).StringFixed(int32(x.Places))),
			strconv.Quote(most.Add(step).StringFixed(int32(x.Places))),
		}
	case Date:
		return []string{`"2026-02-30"`, `"tomorrow"`}
	case Chosen:
		return []string{`"none of these"`}
	case Files:
		return []string{"make([]string, " + x.Most + "+1)"}
	case YesNo:
		return nil
	}
	return []string{fmt.Sprintf(`strings.Repeat("x", %d)`, x.Max+1)}
}

// LeastFiles is how few there may be.
func (x field) LeastFiles() int {
	if x.Optional() {
		return 0
	}
	return 1
}

func (x field) accepted() []accept {
	return slices.DeleteFunc(slices.Clone(accepts), func(a accept) bool {
		return !slices.Contains(x.Accept, a.name)
	})
}

func (x field) acceptedAs(say func(accept) string, between string) string {
	var out []string
	for _, a := range x.accepted() {
		out = append(out, say(a))
	}
	return strings.Join(out, between)
}

// AcceptInGo, AcceptInHTML and AcceptWords are what a file may be.
func (x field) AcceptInGo() string {
	return x.acceptedAs(func(a accept) string { return a.inGo }, " | ")
}

func (x field) AcceptInHTML() string {
	return x.acceptedAs(func(a accept) string { return a.inHTML }, ",")
}

func (x field) AcceptWords() string {
	return x.acceptedAs(func(a accept) string { return a.words }, " or ")
}

// ExampleFile is a file that passes, for the tests: its name, its type and how it starts.
type ExampleFile struct{ Name, Type, Start string }

// ExampleFile is one for this field.
func (x field) ExampleFile() ExampleFile {
	switch x.accepted()[0].name {
	case "PDFs":
		return ExampleFile{"example.pdf", "application/pdf", "%PDF-1.7 an example"}
	case "spreadsheets":
		return ExampleFile{
			"example.xlsx",
			"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
			`PK\x03\x04 an example`,
		}
	}
	return ExampleFile{"example.gif", "image/gif", "GIF89a an example"}
}
