# settings

*In Symfony: a settings table and a form. There is no equivalent component.*

This package manages values that an administrator can change, such as the name of the application, whether emails are sent,
and where replies to them go.

A module declares its settings in the same place as the code that uses them:

```go
var senderName = settings.Text(
	settings.Definition{
		Key:   "email.sender_name",
		Area:  "Email",
		Label: "Sender name",
		Help:  "Who emails appear to come from.",
		Min:   1,
		Max:   60,
	},
	"Shop",
)

name, err := senderName.Get(ctx, q) // a string
```

The Settings page is generated from these declarations, so a form is not needed.

**To add a setting:** declare it and add it to the `Settings` list of the module, which [`app`](../app) passes to
`settings.New`. The last argument is the default value.

Addresses, passwords, and keys belong in the [configuration](../config).
