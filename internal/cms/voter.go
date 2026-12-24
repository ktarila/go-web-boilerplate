package cms

import (
	"github.com/ktarila/go-web-boilerplate/internal/authz"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

// What can be done to the website.
const (
	Edit      authz.Action = "cms.edit"
	Unpublish authz.Action = "cms.unpublish"
	Delete    authz.Action = "cms.delete"
)

// may asks Vote: may.Check to enforce its answer, may.Can to show it.
var may = authz.NewVoter(Vote)

// Vote answers for the website: for a page, or with nil for the site as a
// whole, which can only be edited.
func Vote(actor domain.Actor, action authz.Action, p *store.CmsPage) authz.Answer {
	if !actor.Is(domain.RoleEditor) {
		return authz.Deny("")
	}
	if action == Edit {
		return authz.Grant // an editor may edit any page
	}
	if p == nil {
		return authz.Deny("")
	}
	home := p.Slug == ""
	switch action {
	case Unpublish:
		if home {
			return authz.Deny("The home page is always published.")
		}
		if p.Published == nil {
			return authz.Deny("It is not published.")
		}
	case Delete:
		if home {
			return authz.Deny("The home page cannot be deleted.")
		}
	default:
		return authz.Deny("")
	}
	return authz.Grant
}
