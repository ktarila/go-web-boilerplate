# reqctx

*In Symfony: request attributes, `RequestStack`, and the token storage.*

This package stores the values that middleware adds to the context of a request: the user, the IP address, and the ID
of the request. It also stores the function that the [request log](../server/middleware) uses to count queries.

In Go, a `context.Context` is passed from one function to the next. It carries values such as these, and it is also used
to cancel a query when the browser disconnects.

The values are read by the server. The modules receive the actor as an argument, so they can also be called by a command
or a job.
