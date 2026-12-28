# notify

*In Symfony: Notifier.*

This package notifies users in the application and by email.

```go
e.notify.Send(ctx, q, []string{userID}, notify.Message{
	Kind: "export", Title: "Your spreadsheet of the users is ready", Body: "…", Link: "/admin/users",
})
```

`Send` uses the transaction of the caller, so a notification is saved together with the change it describes. The
user who made the change should be left out of the list. `WithRole` returns the users who have a role. An
administrator can disable the emails in Settings.
