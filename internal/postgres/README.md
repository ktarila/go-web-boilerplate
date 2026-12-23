# postgres

*In Symfony: the Doctrine connection and `wrapInTransaction()`.*

The only way to the database. There are two functions:

```go
db.Read(ctx, func(q *store.Queries) error { … })        // cannot write
db.InTx(ctx, actor, func(q *store.Queries) error { … }) // must say who is acting
```

Return an error from the function and nothing is saved. There is no `flush()` and
no unit of work: each query runs when you call it.

`InTx` insists on an actor because the audit trigger records one. A command uses
`domain.Command`, a job `domain.Job`, and code that nobody signed in for
`domain.Visitor`.

`Translate` turns Postgres's own errors into the ones in [`domain`](../domain): no
row becomes `ErrNotFound`.
