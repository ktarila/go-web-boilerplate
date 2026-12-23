# settings

*In Symfony: a settings table and a form; there is no component for it.*

What an admin may change without a programmer: the app's name, whether emails are
sent, after how many days a ticket closes.

A module declares its settings beside the code that uses them:

```go
var closeAfter = settings.Int(settings.Definition{Key: "tickets.close_after_days", Area: "Tickets",
	Label: "Close answered tickets after", Help: "Days without a reply.", Min: 1, Max: 90}, 7)

days, err := closeAfter.Get(ctx, q) // an int
```

The Settings page builds itself from the declarations, so there is no form to
write.

**To add one:** declare it, and list it in your module's `Settings`, which
[`app`](../app) passes to `settings.New`. The last argument is the default.

Addresses, passwords and keys are [configuration](../config), not settings.
