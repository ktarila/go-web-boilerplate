package users

import (
	"github.com/ktarila/go-web-boilerplate/internal/authz"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

// What can be done to a user.
const (
	ChangeRoles  authz.Action = "user.change_roles"
	Activate     authz.Action = "user.activate"
	Deactivate   authz.Action = "user.deactivate"
	Impersonate  authz.Action = "user.impersonate"
	SendPassword authz.Action = "user.send_password"
)

// may asks Vote: may.Check to enforce its answer, may.Can to show it.
var may = authz.NewVoter(Vote)

// Vote answers for users.
func Vote(actor domain.Actor, action authz.Action, u store.User) authz.Answer {
	if !actor.Is(domain.RoleAdmin) {
		return authz.Deny("")
	}
	self := u.ID == actor.UserID || u.ID == actor.ImpersonatorID
	switch action {
	case ChangeRoles, Activate:
	case Deactivate:
		if self {
			return authz.Deny("You cannot deactivate yourself.")
		}
	case Impersonate:
		switch {
		case actor.Source != domain.SourceWeb:
			return authz.Deny("Only from the app.")
		case actor.ImpersonatorID != "":
			return authz.Deny("Stop impersonating first.")
		case self:
			return authz.Deny("You are already yourself.")
		case !u.Active:
			return authz.Deny("They are deactivated.")
		}
	case SendPassword:
		if !u.Active {
			return authz.Deny("They are deactivated.")
		}
	default:
		return authz.Deny("")
	}
	return authz.Grant
}
