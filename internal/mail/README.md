# mail

*In Symfony: Mailer, with emails sent through Messenger.*

Sends email. `Enqueue` saves one in the caller's transaction, and a worker sends
it. A mail server that is down delays an email and does not lose it.

| | |
|---|---|
| `mail.go` | the settings, `Enqueue`, and the loop that sends, and tries again |
| `compose.go`, `layout.html` | drawing an email, as HTML and as plain text |
| `send.go` | talking to the mail server |
| `actions.go` | the admin's list |

An email is described, not marked up:

```go
mail.Enqueue(ctx, q, "ada@example.com", mail.Content{
	Subject: "Welcome", Heading: "You have an account",
	Paragraphs: []string{"…"}, Action: &mail.Action{Label: "Sign in", URL: "…"},
})
```

In development nothing leaves your machine: mailpit catches it, at
http://localhost:8040.

To tell someone who has an account, use [`notify`](../notify) instead.
