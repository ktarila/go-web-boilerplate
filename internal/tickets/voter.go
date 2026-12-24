package tickets

import (
	"github.com/ktarila/go-web-boilerplate/internal/authz"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

// What can be done to a ticket.
const (
	View    authz.Action = "ticket.view"
	Respond authz.Action = "ticket.reply"
	Assign  authz.Action = "ticket.assign"
	Close   authz.Action = "ticket.close"
	Reopen  authz.Action = "ticket.reopen"
)

// may asks Vote: may.Check to enforce its answer, may.Can to show it.
var may = authz.NewVoter(Vote)

// Vote answers for tickets: the author and the agents may read one and
// reply, and only an agent may assign or close it.
func Vote(actor domain.Actor, action authz.Action, ticket store.Ticket) authz.Answer {
	agent := actor.Is(domain.RoleAgent)
	author := actor.UserID != "" && ticket.AuthorID == actor.UserID
	if !agent && !author {
		return authz.Deny("")
	}
	closed := ticket.Place == string(Closed)
	switch action {
	case View, Reopen:
		return authz.Grant
	case Respond:
		if actor.UserID == "" {
			return authz.Deny("") // a reply needs someone's name on it
		}
		if closed && !author {
			return authz.Deny("This ticket is closed. Reopen it first.")
		}
		return authz.Grant
	case Assign:
		if closed {
			return authz.Deny("This ticket is closed. Reopen it first.")
		}
	case Close:
	default:
		return authz.Deny("")
	}
	if !agent {
		return authz.Deny("") // the page leaves the button out
	}
	return authz.Grant
}
