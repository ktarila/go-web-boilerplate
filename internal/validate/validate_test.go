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
		{"decimal", "-12.50", validate.Decimal(2), true},
		{"decimal without places", "12", validate.Decimal(2), true},
		{"optional decimal", "", validate.Decimal(2), true},
		{"too many places", "12.505", validate.Decimal(2), false},
		{"decimal in words", "1e3", validate.Decimal(2), false},
		{"decimal with a comma", "1,000", validate.Decimal(2), false},
		{"more digits than the column", strings.Repeat("9", 16), validate.Decimal(2), false},
		{"at least", "0.10", validate.Least("0.1"), true},
		{"less than least", "0.09", validate.Least("0.1"), false},
		{"at most", "10", validate.Most("10"), true},
		{"more than most", "10.01", validate.Most("10"), false},
		{"optional, with a least", "", validate.Least("1"), true},
		{"date", "2028-02-29", validate.Day, true},
		{"optional date", "", validate.Day, true},
		{"no such date", "2026-02-29", validate.Day, false},
		{"date the wrong way round", "31-12-2026", validate.Day, false},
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

func TestNumbersThatAreNotText(t *testing.T) {
	n := func(n int64) *int64 { return &n }
	for _, c := range []struct {
		value *int64
		ok    bool
	}{{nil, true}, {n(0), true}, {n(10), true}, {n(-1), false}, {n(11), false}} {
		v := validate.New()
		v.Whole("stock", c.value, 0, 10)
		if (v.Err() == nil) != c.ok {
			t.Errorf("%v: %v", c.value, v.Err())
		}
	}
	v := validate.New()
	v.Given("stock", false)
	if !v.Has("stock") {
		t.Error("a number that was left out was taken")
	}
}
