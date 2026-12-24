package notify_test

import (
	"errors"
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/apptest"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/notify"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

func TestANotificationIsSavedForTheBellAndEmailed(t *testing.T) {
	a := apptest.New(t)
	ctx := t.Context()
	ada := a.User("ada@example.com", domain.RoleMember)
	_, adaActor := a.SignIn("ada@example.com")
	a.User("bola@example.com", domain.RoleMember)
	_, bolaActor := a.SignIn("bola@example.com")
	send := func(users ...string) {
		t.Helper()
		err := a.DB.InTx(ctx, domain.Job("test"), func(q *store.Queries) error {
			return a.Notify.Send(ctx, q, users, notify.Message{
				Kind:  "test",
				Title: "Look at this",
				Body:  "First.\n\nSecond.",
				Link:  "/app/tickets/1",
			})
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	before := apptest.One[int](a, `SELECT count(*) FROM emails WHERE subject = 'Look at this'`)
	send(ada, ada) // twice: told once
	in, err := a.Notify.Inbox(ctx, adaActor)
	if err != nil ||
		in.Unread != 1 ||
		len(in.Items) != 1 ||
		in.Items[0].Title != "Look at this" ||
		in.Items[0].Link != "/app/tickets/1" ||
		in.Items[0].Read {
		t.Fatalf("inbox: %+v, %v", in, err)
	}
	if n := apptest.One[int](
		a,
		`SELECT count(*) FROM emails WHERE subject = 'Look at this' AND to_address = 'ada@example.com' AND text_body LIKE '%Second.%'`,
	); n != before+1 {
		t.Errorf("emails: %d", n)
	}
	if in, _ := a.Notify.Inbox(ctx, bolaActor); in.Unread != 0 || len(in.Items) != 0 {
		t.Errorf("someone else was told: %+v", in)
	}

	// Others cannot read it; the owner can.
	if err := a.Notify.Read(ctx, bolaActor, in.Items[0].ID); err != nil {
		t.Fatal(err)
	}
	in, _ = a.Notify.Inbox(ctx, adaActor)
	if in.Unread != 1 {
		t.Fatalf("someone read another's notification: %+v", in)
	}
	if err := a.Notify.Read(ctx, adaActor, in.Items[0].ID); err != nil {
		t.Fatal(err)
	}
	if in, _ = a.Notify.Inbox(ctx, adaActor); in.Unread != 0 || !in.Items[0].Read {
		t.Errorf("after reading: %+v", in)
	}
	if err := a.Notify.Read(ctx, adaActor, "nonsense"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("a bad id: %v", err)
	}
	if _, err := a.Notify.Inbox(ctx, domain.Visitor); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("a stranger: %v", err)
	}

	// Switched off, the app alone is told.
	a.SQL(`INSERT INTO settings (key, value) VALUES ('notifications.email', 'false')`)
	send(ada)
	if n := apptest.One[int](a, `SELECT count(*) FROM emails WHERE subject = 'Look at this'`); n != before+1 {
		t.Errorf("emailed though switched off: %d", n)
	}
	if in, _ = a.Notify.Inbox(ctx, adaActor); in.Unread != 1 {
		t.Errorf("not told in the app: %+v", in)
	}
	if err := a.Notify.ReadAll(ctx, adaActor); err != nil {
		t.Fatal(err)
	}
	if in, _ = a.Notify.Inbox(ctx, adaActor); in.Unread != 0 {
		t.Errorf("read all: %+v", in)
	}
}
