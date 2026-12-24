package overview_test

import (
	"errors"
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/apptest"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/overview"
)

func TestTheOverviewCounts(t *testing.T) {
	a, ctx := apptest.New(t), t.Context()
	a.User("boss@example.com", domain.RoleAdmin)
	gone := a.User("gone@example.com", domain.RoleAgent)
	if _, err := a.Users.SetActive(ctx, apptest.Admin, gone, false); err != nil {
		t.Fatal(err)
	}
	_, boss := a.SignIn("boss@example.com")
	o, err := overview.Get(ctx, a.DB, boss)
	if err != nil {
		t.Fatal(err)
	}
	if o.ActiveUsers != 1 ||
		o.InactiveUsers != 1 ||
		len(o.Roles) != 1 ||
		o.Roles[0] != (overview.Count{Name: "admin", Count: 1}) {
		t.Errorf("counted %+v", o)
	}
	if len(o.Days) != 14 || o.Days[13].SignIns != 1 || o.Days[13].Done < 4 || o.Days[0].Done != 0 {
		t.Errorf("the days are %+v", o.Days)
	}
	if _, err := overview.Get(
		ctx,
		a.DB,
		domain.Web(gone, []domain.Role{domain.RoleAgent}),
	); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("to someone else: %v", err)
	}
}
