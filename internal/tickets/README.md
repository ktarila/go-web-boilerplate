# tickets

*In Symfony: an entity, repository, service, voter, message handler and form type.*

**The example feature**, a small support desk. A member opens a ticket, an agent
answers and closes it. Read it, copy it, and delete it when you no longer need it
([docs/new-feature.md](../../docs/new-feature.md) lists what to remove).

| File | Shows |
|---|---|
| `tickets.go` | the types, and `New`, which takes the dependencies |
| `actions.go` | what can be done. Each action validates, asks the voter, then saves |
| `voter.go` | who may do it to which ticket |
| `workflow.go` | open, answered, closed, and the moves between them |
| `jobs.go` | telling the agents, and closing stale tickets each night |
| `export.go` | the list as a spreadsheet |
| `tickets_test.go` | the voter alone, then the whole app on a real database |

The rest of it:

- the table: `db/migrations/00009_tickets.sql`
- the SQL: `db/queries/tickets.sql`
- the routes: `internal/server/api/tickets.go`
- the pages: `frontend/src/features/tickets/`
