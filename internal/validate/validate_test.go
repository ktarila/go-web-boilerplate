package validate_test

import (
	"errors"
	"regexp"
	"strings"
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/validate"
)

func TestRules(t *testing.T) {
	small := validate.Matches(regexp.MustCompile(`^[a-z]+$`), "Small letters only.")
	for _, c := range []struct {
		name, value string
		rule        validate.Rule
		ok          bool
	}{
		{"required, empty", "", validate.Required, false},
		{"required, given", "x", validate.Required, true},
		{"max counts characters, not bytes", "ééé", validate.Max(3), true},
		{"over max", "éééé", validate.Max(3), false},
		{"under min", "ab", validate.Min(3), false},
		{"min leaves empty to Required", "", validate.Min(3), true},
		{"email", "ada@example.com", validate.Email, true},
		{"email with a name", "Ada <ada@example.com>", validate.Email, false},
		{"not an email", "ada", validate.Email, false},
		{"optional email", "", validate.Email, true},
		{"one of", "low", validate.OneOf("low", "high"), true},
		{"none of", "huge", validate.OneOf("low", "high"), false},
		{"pattern", "abc", small, true},
		{"not the pattern", "ABC", small, false},
	} {
		if got := c.rule(c.value); (got == "") != c.ok {
			t.Errorf("%s: %q", c.name, got)
		}
	}
}

func TestAValidatorGathersEveryFieldAndTidies(t *testing.T) {
	title, email := "  Hello  ", "nope"
	v := validate.New()
	v.Text("title", &title, validate.Required, validate.Max(10))
	v.Text("email", &email, validate.Required, validate.Email)
	v.At("items.2").Text("label", new(string), validate.Required)
	v.Count("items", 0, 1, 3)
	v.Add("items", "a second message is not kept")

	if title != "Hello" {
		t.Errorf("not trimmed: %q", title)
	}
	var fields domain.FieldErrors
	if !errors.As(v.Err(), &fields) || len(fields) != 3 {
		t.Fatalf("wrong fields: %v", v.Err())
	}
	if fields["items.2.label"] == "" || !strings.Contains(fields["items"], "at least 1") {
		t.Errorf("fields: %v", fields)
	}
	if err := validate.New().Err(); err != nil {
		t.Errorf("nothing wrong, but: %v", err)
	}
}

func TestAListSaysHowManyItMayHoldInItsTag(t *testing.T) {
	type form struct {
		Name  string   `json:"name"`
		Lines []string `json:"lines,omitempty" count:"1,2"`
	}
	for n, wrong := range map[int]string{0: "Add at least 1.", 1: "", 2: "", 3: "Keep this to 2."} {
		v := validate.New()
		v.At("order").Counts(&form{Lines: make([]string, n)})
		var fields domain.FieldErrors
		if errors.As(v.Err(), &fields); fields["order.lines"] != wrong {
			t.Errorf("%d lines: %v", n, fields)
		}
	}
	for _, tag := range []string{"", "4", "4,1", "a,b"} {
		if _, _, err := validate.Limits(tag); err == nil {
			t.Errorf("the tag %q is taken", tag)
		}
	}
}
