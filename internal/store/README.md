# store

*In Symfony: Repositories, generated.*

**Do not edit anything here but this file.** [sqlc](https://sqlc.dev) writes it
from [`db/queries`](../../db/queries), on `make sqlc`.

Each query becomes a method with typed arguments and a typed result:

```go
row, err := q.GetTicket(ctx, id)
```

`models.go` has a struct for each table. They are rows, not entities: changing one
saves nothing, and they load nothing by themselves.

You get a `*store.Queries` from [`postgres`](../postgres), inside a transaction.
