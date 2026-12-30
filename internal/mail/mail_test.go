package mail

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"mime"
	"mime/multipart"
	"net/mail"
	"strings"
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/config"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/postgres"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

func TestAMessage(t *testing.T) {
	c := Content{
		Subject:    "Pay ₦5\r\nBcc: x@example.com",
		Heading:    "Hello <b>",
		Paragraphs: []string{"One & two"},
		Action:     &Action{Label: "Go", URL: "https://example.com/?a=1&b=2"},
	}
	html, err := c.html("App", "The footer")
	if err != nil {
		t.Fatal(err)
	}
	m := message{
		Subject: c.Subject,
		Text:    c.text("The footer"),
		HTML:    html,
		ReplyTo: "help@example.com",
	}
	raw, err := m.bytes(&mail.Address{Name: "App", Address: "no-reply@example.com"}, &mail.Address{
		Address: "a@example.com",
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if got.Header.Get("Bcc") != "" {
		t.Error("a subject can add a header")
	}
	for _, h := range []string{"From", "To", "Date", "Message-Id", "Reply-To"} {
		if got.Header.Get(h) == "" {
			t.Errorf("no %s", h)
		}
	}
	_, p, err := mime.ParseMediaType(got.Header.Get("Content-Type"))
	if err != nil {
		t.Fatal(err)
	}
	parts := multipart.NewReader(got.Body, p["boundary"])
	first, err := parts.NextPart()
	if err != nil {
		t.Fatal(err)
	}
	text, _ := io.ReadAll(first)
	if !strings.Contains(string(text), "One & two") || !strings.Contains(string(text), "The footer") {
		t.Errorf("the plain text is %q", text)
	}
	second, err := parts.NextPart()
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(second)
	if !strings.Contains(string(body), "Hello &lt;b&gt;") {
		t.Errorf("the HTML is %s", body)
	}
	if _, err := parts.NextPart(); err != io.EOF {
		t.Errorf("more than two parts: %v", err)
	}
}

type fake struct {
	fail error
	sent []message
}

func (f *fake) send(_ context.Context, m message) error {
	if f.fail == nil {
		f.sent = append(f.sent, m)
	}
	return f.fail
}

func TestTheOutbox(t *testing.T) {
	db, sql := openTest(t)
	ctx, admin, server := t.Context(), domain.Command("test"), &fake{}
	o := New(db, slog.New(slog.DiscardHandler), config.SMTP{From: "x <no-reply@example.com>"})
	o.sender = server
	sent, refused := 0, 0
	o.OnSend(func(ok bool) {
		if ok {
			sent++
		} else {
			refused++
		}
	})
	if err := o.SendTest(ctx, admin, "nope"); err == nil {
		t.Error("sent to a bad address")
	}
	if err := o.SendTest(ctx, admin, "a@example.com"); err != nil {
		t.Fatal(err)
	}

	if n, _, err := o.Due(ctx); err != nil || n != 1 {
		t.Errorf("%d due: %v", n, err)
	}

	server.fail = errors.New("the server is down")
	for range 5 {
		if ran, err := o.SendNext(ctx); !ran || err != nil {
			t.Fatalf("%v %v", ran, err)
		}
		sql(`UPDATE emails SET run_after = now()`)
	}
	if ran, _ := o.SendNext(ctx); ran {
		t.Error("it never gives up")
	}
	list, err := o.List(ctx, admin, Search{Status: "failed"})
	if err != nil || len(list.Items) != 1 || list.Items[0].LastError != "the server is down" {
		t.Fatalf("%+v %v", list, err)
	}

	server.fail = nil
	if err := o.Retry(ctx, admin, list.Items[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := o.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	if len(server.sent) != 1 ||
		server.sent[0].From != `"Boilerplate" <no-reply@example.com>` ||
		!strings.Contains(server.sent[0].Text, "working") {
		t.Errorf("sent %+v", server.sent)
	}
	if sent != 1 || refused != 5 {
		t.Errorf("reported %d sent and %d refused", sent, refused)
	}
	if n, _, err := o.Due(ctx); err != nil || n != 0 {
		t.Errorf("%d due after sending: %v", n, err)
	}
	if err := o.Retry(ctx, admin, list.Items[0].ID); err == nil {
		t.Error("sent an email twice")
	}
	// The text can hold a live password link, so it does not outlive sending.
	err = db.Read(ctx, func(q *store.Queries) error {
		list, err := q.ListEmails(ctx, store.ListEmailsParams{Lim: 1})
		if err == nil && list[0].Status != "sent" {
			t.Error(list[0].Status)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	sql(
		`DO $$ BEGIN IF EXISTS (SELECT 1 FROM emails WHERE text_body || html_body <> '') THEN RAISE 'the text was kept'; END IF; END $$`,
	)

	// The copy kept for reading stays, for an administrator only.
	read, err := o.Read(ctx, admin, list.Items[0].ID)
	if err != nil || !strings.Contains(read.HTML, "Email is working") {
		t.Errorf("read: %v", err)
	}
	if _, err := o.Read(ctx, domain.Actor{}, list.Items[0].ID); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("read by no one: %v", err)
	}
}

func TestAKeptCopyLeavesOutAPrivateLink(t *testing.T) {
	c := Content{
		Heading: "Set your password",
		Action: &Action{
			Label:   "Set password",
			URL:     "https://example.com/set-password#s3cret",
			Private: true,
		},
	}
	kept, err := c.forReading().html("App", "")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(kept, "s3cret") || !strings.Contains(kept, "private link, not kept") {
		t.Errorf("kept: %s", kept)
	}
	if sent, err := c.html("App", ""); err != nil || !strings.Contains(sent, "s3cret") {
		t.Errorf("sent without its link: %v", err)
	}
	if shown := onScreen(kept); !strings.Contains(shown, "pointer-events:none") {
		t.Error("the links of a copy shown on screen still work")
	}
}

func openTest(t *testing.T) (*postgres.DB, func(string)) {
	t.Helper()
	url := testDatabase(t)
	db, err := postgres.Open(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	return db, func(s string) { execTest(t, url, s) }
}
