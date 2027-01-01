package cms

import (
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/authz"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

func TestVote(t *testing.T) {
	admin := domain.Web("a", []domain.Role{domain.RoleAdmin})
	user := domain.Web("o", []domain.Role{domain.RoleUser})
	home := &store.CmsPage{Slug: "", Published: []byte("{}")}
	live := &store.CmsPage{Slug: "about", Published: []byte("{}")}
	draft := &store.CmsPage{Slug: "about"}
	d := authz.NewVoter(Vote)
	for _, c := range []struct {
		actor   domain.Actor
		action  authz.Action
		subject *store.CmsPage
		allowed bool
	}{
		{admin, Edit, nil, true},
		{admin, Edit, live, true},
		{user, Edit, nil, false},
		{admin, Unpublish, live, true},
		{admin, Unpublish, draft, false},
		{admin, Unpublish, home, false},
		{admin, Delete, draft, true},
		{admin, Delete, home, false},
		{user, Delete, draft, false},
		{admin, Delete, nil, false},
		{admin, "cms.burn", live, false},
	} {
		if got := d.Can(t.Context(), c.actor, c.action, c.subject); got != c.allowed {
			t.Errorf("%v %s %+v: %v", c.actor.Roles, c.action, c.subject, got)
		}
	}
}
