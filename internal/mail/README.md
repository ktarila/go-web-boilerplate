# mail

*In Symfony: Mailer, with emails sent through Messenger.*

This package sends emails. `Enqueue` saves an email in the transaction of the caller, and a worker sends it. If
the mail server is unavailable, the email is sent later.

| | |
|---|---|
| `mail.go` | the settings, `Enqueue`, and the loop that sends emails and retries them |
| `compose.go`, `layout.html` | creating an email as HTML and as plain text |
| `send.go` | the connection to the mail server |
| `actions.go` | listing and retrying emails |

An email is described by its content, and the layout is added by this package:

```go
mail.Enqueue(ctx, q, "ada@example.com", mail.Content{
	Subject: "Welcome", Heading: "You have an account",
	Paragraphs: []string{"…"}, Action: &mail.Action{Label: "Sign in", URL: "…"},
})
```

During development, emails are received by mailpit and can be read at http://localhost:8040.

`OnSend` and `Due` report to the [metrics](../metrics/README.md).

[`notify`](../notify) should be used to contact a user who has an account.
