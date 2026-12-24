// Package tickets is the example feature: a small support desk. A member
// opens a ticket, an agent answers and closes it.
//
// It is here to be read, copied and then deleted. Each file shows one idea:
//
//	tickets.go   the types and New, which takes what the module needs
//	actions.go   what can be done, each a method: validate, check, save
//	voter.go     who may do it to which ticket
//	workflow.go  the places a ticket can be in, and the moves between them
//	jobs.go      work done later, in the background
//	export.go    the list as a spreadsheet
package tickets

import (
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/notify"
	"github.com/ktarila/go-web-boilerplate/internal/postgres"
	"github.com/ktarila/go-web-boilerplate/internal/settings"
	"github.com/ktarila/go-web-boilerplate/internal/store"
	"github.com/ktarila/go-web-boilerplate/internal/workflow"
)

// Tickets is the module.
type Tickets struct {
	db     *postgres.DB
	notify *notify.Notifier
	flow   *workflow.Workflow[store.Ticket]
}

// Tables are the module's: who hears of a change, and their names in the audit
// log. Everyone hears which ticket changed, not what it says: a page asks for
// that, and a voter answers.
var Tables = []domain.Table{
	{Name: "tickets", Label: "Ticket", Heard: domain.Everyone},
	{Name: "ticket_replies", Label: "Reply", Heard: domain.Everyone},
}

// New makes the module. Its arguments are its dependencies, all of them:
// this is constructor injection, written out in internal/app instead of
// worked out by a container.
func New(db *postgres.DB, notifier *notify.Notifier) *Tickets {
	return &Tickets{db: db, notify: notifier, flow: Flow()}
}

// Priority is how soon a ticket needs an answer.
type Priority string

const (
	Low    Priority = "low"
	Normal Priority = "normal"
	High   Priority = "high"
)

// Priorities is every priority, lowest first.
var Priorities = []Priority{Low, Normal, High}

var closeAfter = settings.Int(
	settings.Definition{
		Key:   "tickets.close_after_days",
		Area:  "Tickets",
		Label: "Close answered tickets after",
		Help:  "Days without a reply. The nightly job closes them.",
		Min:   1,
		Max:   90,
	},
	7,
)

// Settings lists this module's settings. The Settings page draws them.
var Settings = []settings.Setting{closeAfter}

// TicketSummary is a ticket in a list.
type TicketSummary struct {
	ID         string    `json:"id"`
	Number     int64     `json:"number"`
	Title      string    `json:"title"`
	Priority   Priority  `json:"priority" enum:"low,normal,high"`
	Place      string    `json:"place" enum:"open,answered,closed"`
	AuthorID   string    `json:"authorId"`
	Author     string    `json:"author"`
	AssigneeID string    `json:"assigneeId"` // "" for nobody
	Assignee   string    `json:"assignee"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

// Ticket is one ticket, for its page.
type Ticket struct {
	TicketSummary
	Body    string    `json:"body"`
	Replies []Reply   `json:"replies"`
	Can     TicketCan `json:"can"`
	// Moves is the workflow's buttons: what can be done from here, by this person.
	Moves []workflow.Option `json:"moves"`
}

// Reply is one message on a ticket.
type Reply struct {
	ID        string    `json:"id"`
	AuthorID  string    `json:"authorId"`
	Author    string    `json:"author"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"createdAt"`
}

// TicketCan is what the person looking may do. The page shows a button only when
// the voter that guards the action would agree.
type TicketCan struct {
	Reply  bool `json:"reply"`
	Assign bool `json:"assign"`
}

// NewTicket is the form that opens one.
type NewTicket struct {
	Title    string `json:"title"`
	Body     string `json:"body"`
	Priority string `json:"priority" enum:"low,normal,high"`
}

// Search narrows the list. A zero field does not.
type Search struct {
	Text     string `query:"search"`
	Place    string `query:"place" enum:"open,answered,closed"`
	Priority string `query:"priority" enum:"low,normal,high"`
	Mine     bool   `query:"mine" doc:"Only those assigned to you."`
	domain.Paging
}

func summary(t store.Ticket, author, assignee string) TicketSummary {
	s := TicketSummary{
		ID:        t.ID,
		Number:    t.Number,
		Title:     t.Title,
		Priority:  Priority(t.Priority),
		Place:     t.Place,
		AuthorID:  t.AuthorID,
		Author:    author,
		Assignee:  assignee,
		CreatedAt: t.CreatedAt,
		UpdatedAt: t.UpdatedAt,
	}
	if t.AssigneeID != nil {
		s.AssigneeID = *t.AssigneeID
	}
	return s
}

func link(id string) string { return "/app/tickets/" + id }
