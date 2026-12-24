# settings

*In Symfony: a settings table and a form. There is no equivalent component.*

This package manages values that an administrator can change, such as the name of the application, whether emails are sent,
and the number of days after which a ticket is closed.

A module declares its settings in the same place as the code that uses them:

```go
var closeAfter = settings.Int(
	settings.Definition{
		Key:   "tickets.close_after_days",
		Area:  "Tickets",
		Label: "Close answered tickets after",
		Help:  "Days without a reply.",
		Min:   1,
		Max:   90,
	},
	7,
)

days, err := closeAfter.Get(ctx, q) // an int
```

The Settings page is generated from these declarations, so a form is not needed.

**To add a setting:** declare it and add it to the `Settings` list of the module, which [`app`](../app) passes to
`settings.New`. The last argument is the default value.

Addresses, passwords, and keys belong in the [configuration](../config).
