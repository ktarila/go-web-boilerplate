package tickets_test

import (
	"errors"
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/apptest"
	"github.com/ktarila/go-web-boilerplate/internal/authz"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/exports"
	"github.com/ktarila/go-web-boilerplate/internal/store"
	"github.com/ktarila/go-web-boilerplate/internal/tickets"
)

var help = tickets.NewTicket{Title: "Help", Body: "The page does not open.", Priority: "high"}

// people signs in one of each: who opens tickets, who answers, and a stranger to both.
func people(t *testing.T, a *apptest.App) (member, agent, other domain.Actor) {
	t.Helper()
	a.User("member@example.com", domain.RoleMember)
	a.User("agent@example.com", domain.RoleAgent)
	a.User("other@example.com", domain.RoleMember)
	_, member = a.SignIn("member@example.com")
	_, agent = a.SignIn("agent@example.com")
	_, other = a.SignIn("other@example.com")
	return member, agent, other
}

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// A voter only looks at what it is given, so this needs no database.
func TestVote(t *testing.T) {
	author, other := domain.Web("author", []domain.Role{domain.RoleMember}),
		domain.Web("other", []domain.Role{domain.RoleMember})
	agent := domain.Web("agent", []domain.Role{domain.RoleAgent})
	open, closed := store.Ticket{AuthorID: "author", Place: "open"},
		store.Ticket{AuthorID: "author", Place: "closed"}
	d := authz.NewVoter(tickets.Vote)
	for _, c := range []struct {
		what    string
		actor   domain.Actor
		action  authz.Action
		subject store.Ticket
		allowed bool
	}{
		{"the author reads it", author, tickets.View, open, true},
		{"an agent reads it", agent, tickets.View, open, true},
		{"another member reads it", other, tickets.View, open, false},
		{"another member replies", other, tickets.Respond, open, false},
		{"the author replies to a closed one", author, tickets.Respond, closed, true},
		{"an agent replies to a closed one", agent, tickets.Respond, closed, false},
		{"the author closes it", author, tickets.Close, open, false},
		{"an agent closes it", agent, tickets.Close, open, true},
		{"the author assigns it", author, tickets.Assign, open, false},
		{"an agent assigns it", agent, tickets.Assign, open, true},
		{"an agent assigns a closed one", agent, tickets.Assign, closed, false},
		{"the author reopens it", author, tickets.Reopen, closed, true},
		{"a job closes it", domain.Job("nightly"), tickets.Close, open, true},
		{"a job replies", domain.Job("nightly"), tickets.Respond, open, false},
		{"a visitor reads it", domain.Visitor, tickets.View, open, false},
		{"an action nobody knows", agent, "ticket.burn", open, false},
	} {
		if got := d.Can(c.actor, c.action, c.subject); got != c.allowed {
			t.Errorf("%s: %v", c.what, got)
		}
	}
}

func TestWhatIsWrongIsSaidFieldByField(t *testing.T) {
	a := apptest.New(t)
	member, _, _ := people(t, a)
	_, err := a.Tickets.Open(t.Context(), member, tickets.NewTicket{
		Title:    "  ",
		Body:     "short",
		Priority: "huge",
	})
	var fields domain.FieldErrors
	if !errors.As(err, &fields) {
		t.Fatalf("opened: %v", err)
	}
	for _, f := range []string{"title", "body", "priority"} {
		if fields[f] == "" {
			t.Errorf("nothing said of the %s: %v", f, fields)
		}
	}
	if n := apptest.One[int](a, `SELECT count(*) FROM jobs`); n != 0 {
		t.Errorf("%d jobs for a ticket that was refused", n)
	}
}

func TestATicketFromOpeningToClosing(t *testing.T) {
	a, ctx := apptest.New(t), t.Context()
	member, agent, other := people(t, a)

	tk, err := a.Tickets.Open(ctx, member, help)
	ok(t, err)
	if tk.Place != "open" || tk.Can.Assign || !tk.Can.Reply || len(tk.Moves) != 0 {
		t.Errorf("opened as %+v", tk)
	}
	if _, err := a.Tickets.Get(ctx, other, tk.ID); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("another member read it: %v", err)
	}
	if _, err := a.Tickets.Reply(ctx, other, tk.ID, "Me too"); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("another member replied: %v", err)
	}

	tk, err = a.Tickets.Assign(ctx, agent, tk.ID, agent.UserID)
	ok(t, err)
	if tk.Assignee != "agent" {
		t.Errorf("assigned to %q", tk.Assignee)
	}
	if _, err := a.Tickets.Assign(ctx, agent, tk.ID, member.UserID); err == nil {
		t.Error("given to someone who does not answer tickets")
	}

	tk, err = a.Tickets.Reply(ctx, agent, tk.ID, "Try again now.")
	ok(t, err)
	if tk.Place != "answered" || len(tk.Replies) != 1 {
		t.Errorf("answered: %+v", tk)
	}
	if in, _ := a.Notify.Inbox(ctx, member); in.Unread != 1 {
		t.Errorf("the author was told %d times", in.Unread)
	}
	tk, err = a.Tickets.Reply(ctx, member, tk.ID, "It still does not open.")
	ok(t, err)
	if tk.Place != "open" {
		t.Errorf("its author's reply left it %s", tk.Place)
	}

	if _, err := a.Tickets.Move(ctx, member, tk.ID, "close", ""); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("its author closed it: %v", err)
	}
	for _, move := range []string{"answer", "burn", ""} { // implied by a reply, unknown, and none
		var fields domain.FieldErrors
		if _, err := a.Tickets.Move(ctx, agent, tk.ID, move, ""); !errors.As(err, &fields) ||
			fields["transition"] == "" {
			t.Errorf("the move %q: %v", move, err)
		}
	}
	tk, err = a.Tickets.Move(ctx, agent, tk.ID, "close", "Fixed")
	ok(t, err)
	if tk.Place != "closed" || tk.Can.Assign || tk.Can.Reply {
		t.Errorf("closed: %+v", tk)
	}
	if n := apptest.One[int](a, `SELECT count(*) FROM workflow_history WHERE subject_id = $1`, tk.ID); n != 4 {
		t.Errorf("%d lines of history", n)
	}
}

func TestTheListIsYourOwnUnlessYouAnswer(t *testing.T) {
	a, ctx := apptest.New(t), t.Context()
	member, agent, other := people(t, a)
	first, err := a.Tickets.Open(ctx, member, help)
	ok(t, err)
	_, err = a.Tickets.Open(ctx, other, tickets.NewTicket{
		Title:    "Invoice",
		Body:     "Please send me an invoice.",
		Priority: "low",
	})
	ok(t, err)

	count := func(who domain.Actor, in tickets.Search) int64 {
		t.Helper()
		page, err := a.Tickets.List(ctx, who, in)
		ok(t, err)
		return page.Total
	}
	if n := count(member, tickets.Search{}); n != 1 {
		t.Errorf("a member sees %d", n)
	}
	if n := count(agent, tickets.Search{}); n != 2 {
		t.Errorf("an agent sees %d", n)
	}
	if n := count(agent, tickets.Search{Text: "INVOICE"}); n != 1 {
		t.Errorf("a search finds %d", n)
	}
	if n := count(agent, tickets.Search{Priority: "high", Place: "open"}); n != 1 {
		t.Errorf("filters find %d", n)
	}
	_, err = a.Tickets.Assign(ctx, agent, first.ID, agent.UserID)
	ok(t, err)
	if n := count(agent, tickets.Search{Mine: true}); n != 1 {
		t.Errorf("mine are %d", n)
	}
	counts, err := a.Tickets.Counts(ctx, member)
	ok(t, err)
	if counts["open"] != 1 || counts["closed"] != 0 {
		t.Errorf("counted %v", counts)
	}
}

// The spreadsheet is asked for with the filters its page was.
func TestTheSpreadsheetHoldsWhatThePageShows(t *testing.T) {
	a, ctx := apptest.New(t), t.Context()
	member, agent, _ := people(t, a)
	first, err := a.Tickets.Open(ctx, member, help)
	ok(t, err)
	_, err = a.Tickets.Open(ctx, member, tickets.NewTicket{
		Title:    "Invoice",
		Body:     "It is the wrong amount.",
		Priority: "low",
	})
	ok(t, err)
	_, err = a.Tickets.Assign(ctx, agent, first.ID, agent.UserID)
	ok(t, err)
	a.RunJobs()
	for _, c := range []struct {
		filters exports.Filters
		rows    int
	}{
		{nil, 2},
		{exports.Filters{"mine": "true"}, 1},
		{exports.Filters{"priority": "low"}, 1},
		{exports.Filters{"place": "closed"}, 0},
		{exports.Filters{"search": "invoice", "mine": "true"}, 0},
	} {
		_, err := a.Exports.Ask(ctx, agent, exports.Request{Kind: "tickets", Filters: c.filters})
		ok(t, err)
		a.RunJobs()
		made, err := a.Exports.Mine(ctx, agent, "tickets")
		ok(t, err)
		if !made[0].Ready || made[0].Rows != c.rows {
			t.Errorf("%v: %d rows, not %d", c.filters, made[0].Rows, c.rows)
		}
	}
	var rule *domain.RuleError
	if _, err := a.Exports.Ask(ctx, agent, exports.Request{
		Kind:    "tickets",
		Filters: exports.Filters{"author": "me"},
	}); !errors.As(err, &rule) {
		t.Errorf("a filter the list does not have: %v", err)
	}
}

func TestTheAgentsAreToldOnceHoweverOftenTheJobRuns(t *testing.T) {
	a, ctx := apptest.New(t), t.Context()
	member, agent, _ := people(t, a)
	_, err := a.Tickets.Open(ctx, member, help)
	ok(t, err)
	if in, _ := a.Notify.Inbox(ctx, agent); in.Unread != 0 {
		t.Error("told before the worker ran")
	}
	a.RunJobs()
	// As if the worker had stopped after telling them, but before saying so.
	a.SQL(`UPDATE jobs SET status = 'queued', finished_at = NULL WHERE kind = 'tickets.announce'`)
	a.RunJobs()
	if in, _ := a.Notify.Inbox(ctx, agent); in.Unread != 1 {
		t.Errorf("told %d times", in.Unread)
	}
	if n := apptest.One[int](a, `SELECT count(*) FROM emails WHERE to_address = 'agent@example.com'`); n != 1 {
		t.Errorf("%d emails", n)
	}
	if n := apptest.One[int](a, `SELECT count(*) FROM jobs WHERE status = 'succeeded'`); n != 1 {
		t.Errorf("%d jobs done", n)
	}
}

func TestTheNightlyJobClosesOnlyWhatIsAnsweredAndQuiet(t *testing.T) {
	a, ctx := apptest.New(t), t.Context()
	member, agent, _ := people(t, a)
	open := func(answer bool, days int) string {
		t.Helper()
		tk, err := a.Tickets.Open(ctx, member, help)
		ok(t, err)
		if answer {
			_, err = a.Tickets.Reply(ctx, agent, tk.ID, "Done.")
			ok(t, err)
		}
		a.SQL(
			`UPDATE tickets SET updated_at = now() - make_interval(days => $2) WHERE id = $1`,
			tk.ID,
			days,
		)
		return tk.ID
	}
	stale, fresh, waiting := open(true, 8), open(true, 6), open(false, 30)
	_, err := a.Jobs.Start(ctx, apptest.Admin, tickets.CloseStaleJob)
	ok(t, err)
	a.RunJobs()
	for id, want := range map[string]string{stale: "closed", fresh: "answered", waiting: "open"} {
		if got := apptest.One[string](a, `SELECT place FROM tickets WHERE id = $1`, id); got != want {
			t.Errorf("one is %s, not %s", got, want)
		}
	}
	if who := apptest.One[string](
		a,
		`SELECT source || ' ' || label FROM audit_log WHERE subject = 'tickets' AND subject_id = $1 ORDER BY id DESC LIMIT 1`,
		stale,
	); who != "job tickets.close_stale" {
		t.Errorf("the audit log says it was %q", who)
	}
}
