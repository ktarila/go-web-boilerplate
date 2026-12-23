# jobs

*In Symfony: Messenger and Scheduler.*

Background work. The queue is a table in Postgres, so there is no broker to run.

```go
err := t.db.InTx(ctx, actor, func(q *store.Queries) error {
	if err := q.InsertTicket(ctx, …); err != nil {
		return err
	}
	_, err := jobs.Enqueue(ctx, q, AnnounceJob, announcement{TicketID: id})
	return err
})
```

`Enqueue` takes the caller's transaction. Either the ticket and its job are both
saved, or neither is.

| | |
|---|---|
| `jobs.go` | `Enqueue`, `Register`, `Nightly`, and the loop that does the work |
| `actions.go` | the admin's list, retrying and starting |

| Messenger | Here |
|---|---|
| message class | a small struct, saved as JSON |
| `#[AsMessageHandler]` | `queue.Register(name, label, handler)` |
| `#[AsCronTask]` | `queue.Nightly(name, label, hour, handler)` |
| `messenger:consume` | `app worker` (`serve` runs one too) |
| retry strategy | five tries, waiting longer each time |
| `failed` transport, `messenger:failed:retry` | the Jobs page, `app job:retry` |

Run as many workers as you like: `FOR UPDATE SKIP LOCKED` gives each job to one
of them.

**A job can run twice.** If a worker is killed, its job starts again ten minutes
later. Write the handler so that a second run does no harm: `announce` in
[`tickets/jobs.go`](../tickets/jobs.go) first claims the announcement, and stops
if it is taken. A job that may last more than ten minutes must call `Progress`.

**To add a job:** a name, a struct and a handler in your module's `jobs.go`,
registered in its `RegisterJobs`, which [`app`](../app) calls.
