package api

import (
	"net/http"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/server/core"
	"github.com/ktarila/go-web-boilerplate/internal/server/route"
	"github.com/ktarila/go-web-boilerplate/internal/tickets"
)

// The example feature's routes. A handler reads the request, calls the module
// and writes what it answers: who may, and what is valid, are the module's.
func (h *Handlers) ticketRoutes() route.Table {
	const post, get, put = http.MethodPost, http.MethodGet, http.MethodPut
	return route.Table{
		{
			Method:  get,
			Path:    "/api/v1/tickets",
			Auth:    route.AuthRequired,
			Access:  members,
			Handler: h.listTickets,
			Doc: route.Doc{
				OperationID: "listTickets",
				Summary:     "Tickets, latest first: all of them for an agent, and a member's own.",
				Response:    domain.Page[tickets.TicketSummary]{},
				Query:       listParams[tickets.Search]("number", "title", "priority", "updated"),
			},
		},
		{
			Method:  post,
			Path:    "/api/v1/tickets",
			Auth:    route.AuthRequired,
			Access:  members,
			Handler: h.openTicket,
			Doc: route.Doc{
				OperationID: "openTicket",
				Summary:     "Open a ticket. The agents are told in the background.",
				Request:     tickets.NewTicket{},
				Response:    tickets.Ticket{},
			},
		},
		{
			Method:  get,
			Path:    "/api/v1/tickets/counts",
			Auth:    route.AuthRequired,
			Access:  members,
			Handler: h.countTickets,
			Doc: route.Doc{
				OperationID: "countTickets",
				Summary:     "How many tickets are open, answered and closed.",
				Response:    map[string]int64{},
			},
		},
		{
			Method:  get,
			Path:    "/api/v1/tickets/{id}",
			Auth:    route.AuthRequired,
			Access:  members,
			Handler: h.getTicket,
			Doc: route.Doc{
				OperationID: "getTicket",
				Summary:     "A ticket and its replies.",
				Response:    tickets.Ticket{},
			},
		},
		{
			Method:  post,
			Path:    "/api/v1/tickets/{id}/replies",
			Auth:    route.AuthRequired,
			Access:  members,
			Handler: h.replyToTicket,
			Doc: route.Doc{
				OperationID: "replyToTicket",
				Summary:     "Reply. An agent's reply answers the ticket; its author's opens it again.",
				Request:     newReplyJSON{},
				Response:    tickets.Ticket{},
			},
		},
		{
			Method:  put,
			Path:    "/api/v1/tickets/{id}/assignee",
			Auth:    route.AuthRequired,
			Access:  agents,
			Handler: h.assignTicket,
			Doc: route.Doc{
				OperationID: "assignTicket",
				Summary:     "Give a ticket to an agent, or to nobody.",
				Request:     assignJSON{},
				Response:    tickets.Ticket{},
			},
		},
		{
			Method:  post,
			Path:    "/api/v1/tickets/{id}/moves",
			Auth:    route.AuthRequired,
			Access:  members,
			Handler: h.moveTicket,
			Doc: route.Doc{
				OperationID: "moveTicket",
				Summary:     "Make one of a ticket's moves, such as closing it.",
				Request:     moveJSON{},
				Response:    tickets.Ticket{},
			},
		},
		{
			Method:  get,
			Path:    "/api/v1/options/agents",
			Auth:    route.AuthRequired,
			Access:  agents,
			Handler: h.findAgents,
			Doc: route.Doc{
				OperationID: "findAgents",
				Summary:     "The people a ticket can be given to who match what is typed, twenty at most.",
				Response:    FoundOptions{},
				Query:       optionParams,
			},
		},
	}
}

var (
	members = []domain.Role{domain.RoleMember}
	agents  = []domain.Role{domain.RoleAgent}
)

type newReplyJSON struct {
	Body string `json:"body"`
}

type assignJSON struct {
	AssigneeID string `json:"assigneeId"`
}

type moveJSON struct {
	Transition string `json:"transition"` // one of the ticket's moves
	Reason     string `json:"reason"`
}

func (h *Handlers) listTickets(w http.ResponseWriter, r *http.Request) {
	page, err := h.App.Tickets.List(r.Context(), core.Actor(r), core.Query[tickets.Search](r))
	h.answer(w, r, page, err)
}

func (h *Handlers) openTicket(w http.ResponseWriter, r *http.Request) {
	if in, ok := core.Read[tickets.NewTicket](w, r); ok {
		t, err := h.App.Tickets.Open(r.Context(), core.Actor(r), in)
		h.answer(w, r, t, err)
	}
}

func (h *Handlers) countTickets(w http.ResponseWriter, r *http.Request) {
	n, err := h.App.Tickets.Counts(r.Context(), core.Actor(r))
	h.answer(w, r, n, err)
}

func (h *Handlers) getTicket(w http.ResponseWriter, r *http.Request) {
	t, err := h.App.Tickets.Get(r.Context(), core.Actor(r), r.PathValue("id"))
	h.answer(w, r, t, err)
}

func (h *Handlers) replyToTicket(w http.ResponseWriter, r *http.Request) {
	if in, ok := core.Read[newReplyJSON](w, r); ok {
		t, err := h.App.Tickets.Reply(r.Context(), core.Actor(r), r.PathValue("id"), in.Body)
		h.answer(w, r, t, err)
	}
}

func (h *Handlers) assignTicket(w http.ResponseWriter, r *http.Request) {
	if in, ok := core.Read[assignJSON](w, r); ok {
		t, err := h.App.Tickets.Assign(r.Context(), core.Actor(r), r.PathValue("id"), in.AssigneeID)
		h.answer(w, r, t, err)
	}
}

func (h *Handlers) moveTicket(w http.ResponseWriter, r *http.Request) {
	if in, ok := core.Read[moveJSON](w, r); ok {
		t, err := h.App.Tickets.Move(
			r.Context(),
			core.Actor(r),
			r.PathValue("id"),
			in.Transition,
			in.Reason,
		)
		h.answer(w, r, t, err)
	}
}

func (h *Handlers) findAgents(w http.ResponseWriter, r *http.Request) {
	h.options(w, r, h.App.Tickets.FindAgents)
}
