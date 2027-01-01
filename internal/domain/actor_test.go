package domain_test

import (
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
)

func TestAnAdminIsThemselvesWhileImpersonating(t *testing.T) {
	admin := domain.Web("admin", []domain.Role{domain.RoleAdmin})
	acting := domain.Web("aisha", nil)
	acting.ImpersonatorID = "admin"
	for _, c := range []struct {
		actor domain.Actor
		user  string
		want  bool
	}{
		{admin, "admin", true},
		{admin, "aisha", false},
		{acting, "aisha", true},
		{acting, "admin", true},
		{acting, "", false},
		{domain.Job("x"), "", false},
	} {
		if got := c.actor.IsSelf(c.user); got != c.want {
			t.Errorf("%s as %q: %v", c.user, c.actor.UserID, got)
		}
	}
}
