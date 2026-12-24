# server/route

*In Symfony: `#[Route]` and `access_control`.*

This package defines the type that describes a route: its address, who may call it, its handler, and its documentation.

```go
{
	Method:  put,
	Path:    "/api/v1/tickets/{id}/assignee",
	Auth:    route.AuthRequired,
	Access:  agents,
	Handler: h.assignTicket,
	Doc: route.Doc{
		OperationID: "assignTicket",
		Summary:     "Give a ticket to an agent, or to nobody.",
		…
	},
},
```

`Table.Validate` runs when the application starts, and reports an error for a route that does not declare who may call it.

The `OperationID` is also used in React. For example, `<Can op="assignTicket">` shows its contents to users whose roles
allow the operation.
