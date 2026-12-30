# jobs

*In Symfony: Messenger and Scheduler.*

This package runs background jobs. The queue is a table in Postgres, so a separate broker is not required.

```go
err := e.db.InTx(ctx, actor, func(q *store.Queries) error {
	id, err := jobs.Enqueue(ctx, q, BuildJob, nil)
	if err != nil {
		return err
	}
	return q.InsertExport(ctx, store.InsertExportParams{ID: id, …})
})
```

`Enqueue` uses the transaction of the caller, so the export and its job are saved together.

| | |
|---|---|
| `jobs.go` | `Enqueue`, `Register`, `Nightly`, and the loop that runs the jobs |
| `actions.go` | listing, retrying, and starting jobs |

| Messenger | Equivalent |
|---|---|
| message class | a struct, which is saved as JSON |
| `#[AsMessageHandler]` | `queue.Register(name, label, handler)` |
| `#[AsCronTask]` | `queue.Nightly(name, label, hour, handler)` |
| `messenger:consume` | `app worker`. `serve` also runs a worker |
| retry strategy | up to five attempts, with a longer delay after each |
| `failed` transport, `messenger:failed:retry` | the Jobs page, `app job:retry` |

Several workers can run at the same time, as `FOR UPDATE SKIP LOCKED` gives each job to one of them.

**A job may run twice.** If a worker stops unexpectedly, its job is started again after ten minutes, so a
handler should be safe to repeat. For example, `announce` in [`tickets/jobs.go`](../tickets/jobs.go) first
marks the ticket as announced, and stops if the ticket was already marked. A job that may take longer than ten
minutes has to call `Progress`.

`OnDone` and `Due` report to the [metrics](../metrics/README.md), so a new job is measured without further code.

**To add a job:** add a name, a struct, and a handler to `jobs.go` in the module, and register the handler in
`RegisterJobs`, which is called by [`app`](../app).
