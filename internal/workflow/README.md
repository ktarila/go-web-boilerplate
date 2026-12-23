# workflow

*In Symfony: the Workflow component.*

A small state machine. An item is in one place, and only a named transition moves
it.

```go
w := workflow.New("ticket", Opened, []workflow.Place{Opened, Answered, Closed},
	workflow.Transition{Name: "close", Label: "Close", From: []workflow.Place{Opened, Answered}, To: Closed},
)
w.Guard("close", …) // refuses, with a reason
```

`Apply` moves an item and keeps a history of who moved it and why. `Options` is
what a person can do next, and the page draws a button for each.

`app workflow:dump` prints them as Mermaid diagrams.

**To use it:** copy [`tickets/workflow.go`](../tickets/workflow.go). Its guards ask
the voter, so a rule is written once.
