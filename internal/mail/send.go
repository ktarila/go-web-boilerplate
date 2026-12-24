package mail

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"fmt"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"strconv"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/config"
)

// message is one email, ready to go.
type message struct {
	From, ReplyTo, To, Subject, Text, HTML string
}

// sender delivers an email; tests have their own.
type sender interface {
	send(ctx context.Context, m message) error
}

// relay sends through a mail server: mailpit in development, SES in production.
type relay struct{ config.SMTP }

func (r relay) send(ctx context.Context, m message) error {
	from, err := mail.ParseAddress(m.From)
	if err != nil {
		return fmt.Errorf("the sender %q: %w", m.From, err)
	}
	to, err := mail.ParseAddress(m.To)
	if err != nil {
		return fmt.Errorf("the recipient %q: %w", m.To, err)
	}
	body, err := m.bytes(from, to)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(
		ctx,
		"tcp",
		net.JoinHostPort(r.Host, strconv.Itoa(r.Port)),
	)
	if err != nil {
		return err
	}
	if t, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(t)
	}
	c, err := smtp.NewClient(conn, r.Host)
	if err != nil {
		_ = conn.Close()
		return err
	}
	defer c.Close()
	if ok, _ := c.Extension("STARTTLS"); ok {
		if err := c.StartTLS(&tls.Config{ServerName: r.Host}); err != nil {
			return err
		}
	}
	if r.User != "" {
		// Refuses to send the password unless the connection is encrypted.
		if err := c.Auth(smtp.PlainAuth("", r.User, r.Pass, r.Host)); err != nil {
			return err
		}
	}
	if err := c.Mail(from.Address); err != nil {
		return err
	}
	if err := c.Rcpt(to.Address); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(body); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	// It has been accepted; a failure to say goodbye is not a failure.
	_ = c.Quit()
	return nil
}

// bytes is the message as a mail server takes it: plain text and
// HTML, whichever the reader's program prefers.
func (m message) bytes(from, to *mail.Address) ([]byte, error) {
	var b bytes.Buffer
	header := func(name, value string) { fmt.Fprintf(&b, "%s: %s\r\n", name, value) }
	header("From", from.String())
	if m.ReplyTo != "" {
		header("Reply-To", (&mail.Address{Address: m.ReplyTo}).String())
	}
	header("To", to.String())
	header("Subject", mime.QEncoding.Encode("utf-8", m.Subject))
	header("Date", time.Now().Format(time.RFC1123Z))
	_, host, _ := bytes.Cut([]byte(from.Address), []byte("@"))
	header("Message-ID", "<"+rand.Text()+"@"+string(host)+">")
	header("MIME-Version", "1.0")

	either := multipart.NewWriter(&b)
	header("Content-Type", "multipart/alternative; boundary="+either.Boundary())
	b.WriteString("\r\n")
	if err := text(either, "text/plain", m.Text); err != nil {
		return nil, err
	}
	if err := text(either, "text/html", m.HTML); err != nil {
		return nil, err
	}
	err := either.Close()
	return b.Bytes(), err
}

func text(w *multipart.Writer, kind, body string) error {
	p, err := w.CreatePart(textproto.MIMEHeader{
		"Content-Type":              {kind + "; charset=utf-8"},
		"Content-Transfer-Encoding": {"quoted-printable"},
	})
	if err != nil {
		return err
	}
	q := quotedprintable.NewWriter(p)
	if _, err := q.Write([]byte(body)); err != nil {
		return err
	}
	return q.Close()
}
