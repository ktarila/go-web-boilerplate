# reqctx

*In Symfony: request attributes, `RequestStack` and the token storage.*

What middleware puts on a request's context: who is calling, from where, and the
request's id.

In Go a `context.Context` is passed down through every call. It carries values
like these, and is also how a query is stopped when the browser goes away.

Only the edges read it. A module is *given* its actor, as an argument, so it works
the same when a command or a job calls it.
