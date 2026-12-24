// Package settings is what an admin may change without a programmer. Each
// module lists its own settings beside the code that uses them, with Text,
// Bool or Int; the Settings page builds itself from those lists.
package settings

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/mail"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/postgres"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

// Kind is how a setting is edited.
type Kind string

const (
	KindText  Kind = "text"
	KindEmail Kind = "email" // may be empty
	KindBool  Kind = "bool"
	KindInt   Kind = "int"
	KindList  Kind = "list" // lines of text
)

// Definition describes a setting.
type Definition struct {
	Key   string // area.name
	Area  string // the heading it is under
	Label string
	Help  string
	Kind  Kind
	// Min and Max limit a number's value, or a text's length.
	Min, Max int

	fallback any
	// parse reads and checks a value; its error is meant for the person.
	parse func(json.RawMessage) (any, error)
}

func (d Definition) definition() Definition { return d }

// Setting is any setting.
type Setting interface{ definition() Definition }

// Value is a setting of type T.
type Value[T any] struct{ Definition }

// Get is the setting's value now: the admin's, or the default.
func (v Value[T]) Get(ctx context.Context, q *store.Queries) (T, error) {
	var zero T
	raw, err := q.GetSetting(ctx, v.Key)
	if errors.Is(err, pgx.ErrNoRows) {
		return v.fallback.(T), nil
	}
	if err != nil {
		return zero, err
	}
	out, err := v.parse(raw)
	if err != nil {
		// Saved before the limits were tightened.
		return v.fallback.(T), nil
	}
	return out.(T), nil
}

func decode[T any](raw json.RawMessage, wrong string) (T, error) {
	var v *T
	if err := json.Unmarshal(raw, &v); err != nil || v == nil {
		var zero T
		return zero, errors.New(wrong)
	}
	return *v, nil
}

// Bool is an on or off setting.
func Bool(d Definition, fallback bool) Value[bool] {
	d.Kind, d.fallback = KindBool, fallback
	d.parse = func(raw json.RawMessage) (any, error) {
		return decode[bool](raw, "Choose on or off.")
	}
	return Value[bool]{d}
}

// Int is a whole number from d.Min to d.Max.
func Int(d Definition, fallback int) Value[int] {
	d.Kind, d.fallback = KindInt, fallback
	d.parse = func(raw json.RawMessage) (any, error) {
		wrong := fmt.Sprintf("Enter a whole number from %d to %d.", d.Min, d.Max)
		n, err := decode[int](raw, wrong)
		if err == nil && (n < d.Min || n > d.Max) {
			err = errors.New(wrong)
		}
		return n, err
	}
	return Value[int]{d}
}

// Text is a line of text, from d.Min to d.Max characters. Set d.Kind to
// KindEmail for an email address.
func Text(d Definition, fallback string) Value[string] {
	if d.Kind == "" {
		d.Kind = KindText
	}
	if d.Max == 0 {
		d.Max = 200
	}
	d.fallback = fallback
	d.parse = func(raw json.RawMessage) (any, error) {
		s, err := decode[string](raw, "Enter some text.")
		s = strings.TrimSpace(s)
		switch n := utf8.RuneCountInString(s); {
		case err != nil:
		case n < d.Min:
			err = errors.New("This cannot be empty.")
		case n > d.Max:
			err = fmt.Errorf("Use at most %d characters.", d.Max)
		case strings.ContainsAny(s, "\r\n"):
			err = errors.New("Keep this to one line.")
		case d.Kind == KindEmail && s != "":
			if a, bad := mail.ParseAddress(s); bad != nil || a.Address != s {
				err = errors.New("Enter a valid email address.")
			}
		}
		return s, err
	}
	return Value[string]{d}
}

// List is a list of short lines, from d.Min to d.Max of them, each at most
// 100 characters. Blank lines and repeats are dropped.
func List(d Definition, fallback []string) Value[[]string] {
	d.Kind, d.fallback = KindList, fallback
	if d.Max == 0 {
		d.Max = 50
	}
	d.parse = func(raw json.RawMessage) (any, error) {
		lines, err := decode[[]string](raw, "Enter one item on each line.")
		if err != nil {
			return lines, err
		}
		out := []string{}
		for _, l := range lines {
			l = strings.TrimSpace(l)
			switch {
			case l == "" || slices.Contains(out, l):
			case utf8.RuneCountInString(l) > 100:
				return nil, fmt.Errorf("Keep each item to 100 characters: %.20s… is longer.", l)
			case strings.ContainsAny(l, "\r\n"):
				return nil, errors.New("Put each item on its own line.")
			default:
				out = append(out, l)
			}
		}
		if len(out) < d.Min || len(out) > d.Max {
			return nil, fmt.Errorf("Enter from %d to %d items.", d.Min, d.Max)
		}
		return out, nil
	}
	return Value[[]string]{d}
}

// Settings is every setting in the app.
type Settings struct {
	db  *postgres.DB
	all []Definition
}

// Tables are the module's: who hears of a change, and their names in the audit
// log. Settings, such as the app's name, show on every page.
var Tables = []domain.Table{{Name: "settings", Label: "Setting", Heard: domain.Everyone}}

// New takes each module's settings, in the order the page shows them. A key
// used twice is a bug, and panics.
func New(db *postgres.DB, lists ...[]Setting) *Settings {
	s := &Settings{db: db}
	seen := map[string]bool{}
	for _, x := range slices.Concat(lists...) {
		d := x.definition()
		if seen[d.Key] {
			panic("two settings are called " + d.Key)
		}
		seen[d.Key] = true
		s.all = append(s.all, d)
	}
	return s
}

// Current is a setting and its value.
type Current struct {
	Key     string `json:"key"`
	Area    string `json:"area"`
	Label   string `json:"label"`
	Help    string `json:"help"`
	Kind    Kind   `json:"kind" enum:"text,email,bool,int,list"`
	Min     int    `json:"min"`
	Max     int    `json:"max"`
	Value   any    `json:"value"`
	Default any    `json:"default"`
	Changed bool   `json:"changed"`
}

// load is the values an admin has changed.
func (s *Settings) load(ctx context.Context, q *store.Queries) (map[string]any, error) {
	rows, err := q.ListSettings(ctx)
	if err != nil {
		return nil, err
	}
	out := map[string]any{}
	for _, r := range rows {
		if d, ok := s.find(r.Key); ok {
			if v, err := d.parse(r.Value); err == nil {
				out[r.Key] = v
			}
		}
	}
	return out, nil
}

func (s *Settings) find(key string) (Definition, bool) {
	for _, d := range s.all {
		if d.Key == key {
			return d, true
		}
	}
	return Definition{}, false
}

// General is the settings that belong to no module.
var (
	AppName = Text(
		Definition{
			Key:   "general.app_name",
			Area:  "General",
			Label: "App name",
			Help:  "Shown in the header and in emails.",
			Min:   1,
			Max:   40,
		},
		"Boilerplate",
	)
	ContactEmail = Text(
		Definition{
			Key:   "general.contact_email",
			Area:  "General",
			Label: "Contact email",
			Help:  "Where people are told to write for help.",
			Kind:  KindEmail,
		},
		"",
	)
	ContactPhone = Text(
		Definition{Key: "general.contact_phone", Area: "General", Label: "Contact phone", Max: 40},
		"",
	)
)

// General lists them.
var General = []Setting{AppName, ContactEmail, ContactPhone}
