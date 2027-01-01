package settings_test

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/apptest"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/reqctx"
	"github.com/ktarila/go-web-boilerplate/internal/settings"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

func TestSettingsReadTogetherAreTheSame(t *testing.T) {
	a, ctx := apptest.New(t), t.Context()
	err := a.DB.Read(ctx, func(q *store.Queries) error {
		asked := 0
		counted := reqctx.WithOnQuery(ctx, func(string, time.Duration) { asked++ })
		one, err := settings.AppName.Get(counted, q)
		if err != nil {
			return err
		}
		together, err := settings.Together(counted, q)
		if err != nil {
			return err
		}
		before := asked
		for range 3 {
			if got, err := settings.AppName.Get(together, q); err != nil || got != one {
				t.Errorf("%q and not %q, %v", got, one, err)
			}
		}
		if before != 2 || asked != before {
			t.Errorf("%d queries, then %d more", before, asked-before)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestSettings(t *testing.T) {
	a, ctx := apptest.New(t), t.Context()
	raw := func(s string) json.RawMessage { return json.RawMessage(s) }
	save := func(key, value string) error {
		return a.Settings.Save(ctx, apptest.Admin, map[string]json.RawMessage{key: raw(value)})
	}
	name := func() string {
		p, err := a.Public(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return p.Name
	}
	before := name()
	for key, bad := range map[string][]string{
		"general.app_name": {
			`""`,
			`"   "`,
			`5`,
			`true`,
			`"a\nb"`,
			`"0123456789012345678901234567890123456789x"`,
		},
		"general.contact_email": {
			`"nope"`,
			`"Aisha <a@example.com>"`,
			`"a@example.com\r\nBcc: x@example.com"`,
		},
		"notifications.email":      {`"yes"`, `1`},
		"tickets.close_after_days": {`0`, `91`, `"7"`},
		"no.such_setting":          {`"x"`},
	} {
		for _, value := range bad {
			var fields domain.FieldErrors
			if err := save(key, value); !errors.As(err, &fields) || fields[key] == "" {
				t.Errorf("%s = %s: %v", key, value, err)
			}
		}
	}

	// All or nothing.
	err := a.Settings.Save(ctx, apptest.Admin, map[string]json.RawMessage{
		"general.app_name":      raw(`"New"`),
		"general.contact_email": raw(`"nope"`),
	})
	if err == nil || name() != before {
		t.Errorf("half of a bad save was kept: %v, %s", err, name())
	}

	if err := save("general.app_name", `"  Support "`); err != nil || name() != "Support" {
		t.Errorf("%v %q", err, name())
	}
	if c := apptest.One[string](
		a,
		`SELECT changes -> 'value' ->> 1 FROM audit_log WHERE subject = 'settings' AND subject_id = 'general.app_name'`,
	); c != "Support" {
		t.Errorf("the audit log says %q", c)
	}
	if err := save("general.app_name", `null`); err != nil || name() != before {
		t.Errorf("reset: %v %q", err, name())
	}
	if err := save("general.contact_email", `""`); err != nil {
		t.Errorf("no contact email: %v", err)
	}

	// A value saved before the limits were tightened.
	a.SQL(`INSERT INTO settings VALUES ('general.app_name', '5')`)
	if name() != before {
		t.Errorf("a saved value that is no longer allowed gives %q", name())
	}
	nosy := domain.Web("x", []domain.Role{domain.RoleUser})
	if err := a.Settings.Save(ctx, nosy, nil); !errors.Is(err, domain.ErrForbidden) {
		t.Error(err)
	}
	if _, err := a.Settings.List(ctx, nosy); !errors.Is(err, domain.ErrForbidden) {
		t.Error(err)
	}
}
