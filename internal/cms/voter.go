package cms

import (
	"strings"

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

// Vote answers for the website. The subject is a page, or nil for the site
// as a whole.
func Vote(actor domain.Actor, action authz.Action, subject any) authz.Answer {
	if !strings.HasPrefix(string(action), "cms.") {
		return authz.Abstain
	}
	if !actor.Is(domain.RoleEditor) {
		return authz.Deny("")
	}
	p, _ := subject.(store.CmsPage)
	home := subject != nil && p.Slug == ""
	switch action {
	case Edit:
		return authz.Grant // an editor may edit any page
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
		return authz.Abstain
	}
	return authz.Grant
}
