# server/route

*In Symfony: `#[Route]` and `access_control`.*

How a route is declared: its address, who may call it, what it does and how it is
described, all in one place.

```go
{Method: put, Path: "/api/v1/tickets/{id}/assignee", Auth: route.AuthRequired, Access: agents, Handler: h.assignTicket,
	Doc: route.Doc{OperationID: "assignTicket", Summary: "Give a ticket to an agent, or to nobody.", …}},
```

`Table.Validate` runs when the app starts. A route that forgets to say who may
call it is an error, not an open door.

The OperationID names the operation to React as well: `<Can op="assignTicket">`
shows its children to those whose roles allow the call.
