# workflow

*In Symfony: the Workflow component.*

This package is a small state machine. An item is in one place at a time, and named transitions move it to another place.

```go
w := workflow.New[store.Ticket](
	"ticket",
	Opened,
	[]workflow.Place{Opened, Answered, Closed},
	workflow.Transition{
		Name:  "close",
		Label: "Close",
		From:  []workflow.Place{Opened, Answered},
		To:    Closed,
	},
)
w.Guard("close", …) // refuses, with a reason
```

`Apply` moves an item and records who moved it and the reason. `Options` returns the transitions that are available to a user,
which are shown on the page as buttons.

A transition that is made by doing something else, as a reply answers a ticket, is marked `Implied` and has no button.

`app workflow:dump` prints the workflows as Mermaid diagrams.

**To add a workflow:** follow [`tickets/workflow.go`](../tickets/workflow.go), in which the guards call the voter so that each rule
is defined once, and add it to `Workflows` in [`app`](../app). The app does not start if a transition has no guard.
