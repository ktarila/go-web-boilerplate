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

// Has reports whether something is wrong with a field already.
func (v *Validator) Has(field string) bool { return v.errs[v.prefix+field] != "" }

// Err is everything wrong, as a domain.FieldErrors, or nil.
func (v *Validator) Err() error { return v.errs.Err() }
