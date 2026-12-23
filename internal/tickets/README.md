# tickets

*In Symfony: an entity, repository, service, voter, message handler, and form type.*

This is **the example feature**, a small support desk. A member opens a ticket, and an agent answers and closes it. It can be
copied as the starting point of another feature, and deleted when it is no longer needed.
[docs/new-feature.md](../../docs/new-feature.md) lists the files to remove.

| File | Contents |
|---|---|
| `tickets.go` | the types, and `New`, which takes the dependencies |
| `actions.go` | the actions. Each validates the input, asks the voter, and saves the change |
| `voter.go` | the permissions for a ticket |
| `workflow.go` | the states (open, answered, and closed) and the transitions between them |
| `jobs.go` | notifying the agents, and closing inactive tickets each night |
| `export.go` | the list as a spreadsheet |
| `tickets_test.go` | tests of the voter, and of the application with a real database |

The other parts of the feature are in:

- `db/migrations/00009_tickets.sql` (the tables)
- `db/queries/tickets.sql` (the queries)
- `internal/server/api/tickets.go` (the routes)
- `frontend/src/features/tickets/` (the pages)
