# notify

*In Symfony: Notifier.*

Tells people things: a notification under the bell, and the same words by email.

```go
t.notify.Send(ctx, q, []string{agentID}, notify.Message{
	Kind: "ticket", Title: "Ticket #12 is yours", Body: "…", Link: "/app/tickets/…",
})
```

`Send` takes the caller's transaction, so nobody hears of something that did not
happen. Whoever caused it should not be in the list. `WithRole` finds everyone
holding a role. An admin can turn the emails off in Settings.
