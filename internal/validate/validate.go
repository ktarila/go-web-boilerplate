// Package validate checks what people type, field by field, as Symfony's
// Validator does. A constraint here is a plain function instead of an
// attribute, so the compiler checks the rules along with everything else.
//
//	v := validate.New()
//	v.Text("title", &in.Title, validate.Required, validate.Max(120))
//	v.Text("email", &in.Email, validate.Required, validate.Email)
//	if err := v.Err(); err != nil {
//		return err // a domain.FieldErrors: HTTP 422, a message under each field
//	}
package validate

import (
	"fmt"
	"net/mail"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
)

// Rule is a constraint on a piece of text. It answers with what is wrong, in
// words for the person, or "" when nothing is. To make your own, write a
// function. Every rule but Required passes an empty value, as in Symfony, so
// an optional field needs no special case.
type Rule func(value string) string

// Required refuses an empty value: NotBlank.
func Required(value string) string {
	if value == "" {
		return "This cannot be empty."
	}
	return ""
}

// Max limits the length, in characters: Length(max: n).
func Max(n int) Rule {
	return func(value string) string {
		if utf8.RuneCountInString(value) > n {
			return fmt.Sprintf("Keep this to %d characters.", n)
		}
		return ""
	}
}

// Min asks for at least n characters: Length(min: n).
func Min(n int) Rule {
	return func(value string) string {
		if value != "" && utf8.RuneCountInString(value) < n {
			return fmt.Sprintf("Use at least %d characters.", n)
		}
		return ""
	}
}

// Email asks for a plain email address: Email.
func Email(value string) string {
	if value == "" {
		return ""
	}
	if a, err := mail.ParseAddress(value); err != nil || a.Address != value || len(value) > 254 {
		return "Enter a valid email address."
	}
	return ""
}

// OneOf allows only these: Choice.
func OneOf[T ~string](choices ...T) Rule {
	return func(value string) string {
		if value != "" && !slices.Contains(choices, T(value)) {
			return "Choose one of the options."
		}
		return ""
	}
}

// Matches asks for a pattern, and says message when it is not met: Regex.
func Matches(pattern *regexp.Regexp, message string) Rule {
	return func(value string) string {
		if value != "" && !pattern.MatchString(value) {
			return message
		}
		return ""
	}
}

// Validator gathers what is wrong with a form. The first message for a field
// is the one kept.
type Validator struct {
	errs   domain.FieldErrors
	prefix string
}

// New starts with nothing wrong.
func New() *Validator { return &Validator{errs: domain.FieldErrors{}} }

// At checks something inside the form, naming its fields after where it is:
// At("items.2") turns "title" into "items.2.title". This is Symfony's Valid.
func (v *Validator) At(path string) *Validator {
	return &Validator{errs: v.errs, prefix: v.prefix + path + "."}
}

// Add says what is wrong with a field, for a rule no function here covers.
func (v *Validator) Add(field, message string) {
	if _, already := v.errs[v.prefix+field]; !already {
		v.errs[v.prefix+field] = message
	}
}

// Text trims the value, in place, and applies the rules in order.
func (v *Validator) Text(field string, value *string, rules ...Rule) {
	*value = strings.TrimSpace(*value)
	for _, rule := range rules {
		if message := rule(*value); message != "" {
			v.Add(field, message)
			return
		}
	}
}

// Count checks how many of something there are: Count.
func (v *Validator) Count(field string, n, least, most int) {
	switch {
	case n < least:
		v.Add(field, fmt.Sprintf("Add at least %d.", least))
	case n > most:
		v.Add(field, fmt.Sprintf("Keep this to %d.", most))
	}
}

// Counts checks each list in the struct s points to against its count tag,
// such as `count:"1,4"`. The tag is also in the API's description, and from
// there in the React app, so a limit is written once.
func (v *Validator) Counts(s any) {
	at := reflect.ValueOf(s).Elem()
	for i := range at.NumField() {
		field := at.Type().Field(i)
		tag, ok := field.Tag.Lookup("count")
		if !ok {
			continue
		}
		least, most, err := Limits(tag)
		if err != nil {
			panic(fmt.Sprintf("%s.%s: %v", at.Type(), field.Name, err))
		}
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		v.Count(name, at.Field(i).Len(), least, most)
	}
}

// Limits reads a count tag.
func Limits(tag string) (least, most int, err error) {
	if _, err := fmt.Sscanf(tag, "%d,%d", &least, &most); err != nil || least > most {
		return 0, 0, fmt.Errorf("the count %q is not a least and a most, such as 1,4", tag)
	}
	return least, most, nil
}

// Has reports whether something is wrong with a field already.
func (v *Validator) Has(field string) bool { return v.errs[v.prefix+field] != "" }

// Err is everything wrong, as a domain.FieldErrors, or nil.
func (v *Validator) Err() error { return v.errs.Err() }
