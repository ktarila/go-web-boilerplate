# postgres

*In Symfony: the Doctrine connection and `wrapInTransaction()`.*

The database is accessed through two functions:

```go
db.Read(ctx, func(q *store.Queries) error { … })        // cannot write
db.InTx(ctx, actor, func(q *store.Queries) error { … }) // must say who is acting
```

If the function passed to them returns an error, the transaction is rolled back. There is no equivalent of
`flush()` or the unit of work, as each query is executed when it is called.

`InTx` requires an actor because the audit trigger records it. A command uses `domain.Command`, a job uses
`domain.Job`, and a request from a user who is not signed in uses `domain.Visitor`.

`tracer.go` times each query, for the [metrics](../metrics/README.md), for the [trace](../tracing/README.md) it is part of
and, if a web request made it, for the [request log](../server/middleware/README.md#the-request-log). `Stats` gives the state of the connection pool.

`Translate` converts errors from Postgres into the errors in [`domain`](../domain). For example, a query that finds no
row returns `ErrNotFound`.
