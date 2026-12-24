package live

import (
	"log/slog"
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
)

func TestWhoHearsWhat(t *testing.T) {
	admin, staff := domain.Web("a", []domain.Role{domain.RoleAdmin}),
		domain.Web("s", []domain.Role{domain.RoleAgent})
	h := New("", slog.New(slog.DiscardHandler), []domain.Table{
		{Name: "users", Heard: domain.HeardBy(domain.RoleAdmin).AndOwner("me")},
		{Name: "exports", Heard: domain.Nobody.AndOwner("exports")},
		{Name: "settings", Heard: domain.Everyone},
		{Name: "drafts", Heard: domain.HeardBy(domain.RoleEditor)},
		{Name: "secrets"},
	})
	for _, c := range []struct {
		who   domain.Actor
		event Event
		want  Event
		heard bool
	}{
		{admin, Event{"users", "x"}, Event{"users", "x"}, true},
		{staff, Event{"users", "x"}, Event{}, false},
		{staff, Event{"users", "s"}, Event{Topic: "me"}, true},
		{admin, Event{"exports", "s"}, Event{}, false},
		{staff, Event{"exports", "s"}, Event{Topic: "exports"}, true},
		{domain.Command("x"), Event{"exports", ""}, Event{}, false}, // nobody's
		{admin, Event{"drafts", "1"}, Event{"drafts", "1"}, true},   // an admin is an editor too
		{staff, Event{"drafts", "1"}, Event{}, false},
		{admin, Event{"secrets", "1"}, Event{}, false},
		{staff, Event{"settings", "k"}, Event{"settings", "k"}, true},
		{domain.Web("n", nil), Event{"ping", ""}, Event{"ping", ""}, true}, // signed in, with no roles
		{staff, Reset, Reset, true},
		{admin, Event{"a_table_nobody_thought_about", "1"}, Event{}, false},
	} {
		got, heard := h.hears(c.who, c.event)
		if heard != c.heard || (heard && got != c.want) {
			t.Errorf("%s hearing %+v: %+v %v", c.who.UserID, c.event, got, heard)
		}
	}
}

func TestASlowReaderIsDroppedAndHoldsNobodyUp(t *testing.T) {
	h := New("", slog.New(slog.DiscardHandler), nil)
	slow := h.Subscribe(domain.Web("s", nil))
	for range 1000 {
		h.publish(Reset)
	}
	n := 0
	for range slow.Events() {
		n++
	}
	if n == 0 || n > 100 {
		t.Errorf("%d waiting", n)
	}
	slow.Close() // twice is fine
	h.Close()
	if _, open := <-h.Subscribe(domain.Web("s", nil)).Events(); open {
		t.Error("the hub is closed, but took a subscription")
	}
}
