package cms

import (
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/authz"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

func TestVote(t *testing.T) {
	editor := domain.Web("e", []domain.Role{domain.RoleEditor})
	admin := domain.Web("a", []domain.Role{domain.RoleAdmin})
	member := domain.Web("o", []domain.Role{domain.RoleMember})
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
		{editor, Edit, nil, true},
		{admin, Edit, live, true},
		{member, Edit, nil, false},
		{editor, Unpublish, live, true},
		{editor, Unpublish, draft, false},
		{editor, Unpublish, home, false},
		{editor, Delete, draft, true},
		{admin, Delete, home, false},
		{member, Delete, draft, false},
		{editor, Delete, nil, false},
		{editor, "cms.burn", live, false},
	} {
		if got := d.Can(c.actor, c.action, c.subject); got != c.allowed {
			t.Errorf("%v %s %+v: %v", c.actor.Roles, c.action, c.subject, got)
		}
	}
}
