# tracing

*In Symfony: the profiler.*

This package records what a request, a job, or a command did, step by step: the handler, the action, the voter's answer, and
each query, with its file, its line, and the time it took. In development it feeds a toolbar, and in production it is sent to
a monitoring service.

```
PUT /api/v1/admin/users/{id}/active       409, 2.0 ms
├ users.Users.Authenticate                internal/users/actions.go:317
│ └ GetLiveSession                        internal/store/sessions.sql.go:117
└ api.Handlers.setActive                  internal/server/api/users.go:123
  └ users.Users.SetActive                 internal/users/actions.go:534
    ├ GetUser                             internal/store/users.sql.go:17
    └ users.Vote                          internal/users/voter.go:22, refused user.deactivate
```

An administrator tried to deactivate themselves here, and the voter refused.

## The Dev toolbar

`make dev` adds a bar to the bottom of each page. It has the number of requests the page made, their queries, and the slowest.
Press it to see each request:

- **Steps** has the tree above, with a line for when each step ran. Press an action to see every method of ours that led to
  it, and a query to see its SQL.
- **Queries** has each query once, with how often it ran. One that ran five times or more may be in a loop.
- **Jobs** are in the list on the left, as they have no page.

**For a command,** add `--trace`, as in `app user:list --trace`. It prints the tree to stderr.

The toolbar is in [`frontend/src/dev`](../../frontend/src/dev), which is left out of what is built. `Recent` keeps the newest
100 traces in the memory of the server, and `internal/server/toolbar.go` serves them at `/api/dev/traces`. With
`APP_ENV=prod` nothing is kept, and the address does not exist.

The shared modules record the steps, so **a new feature needs nothing**:

| Step | Recorded by | Also says |
|---|---|---|
| the route | `Trace` in [`middleware`](../server/middleware) | the status, and `app.request_id`, which is in the [request log](../server/middleware/README.md#the-request-log) |
| the handler | `build` in [`server`](../server) | |
| an action | `Read` and `InTx` in [`postgres`](../postgres) | `app.writes`, and the line that asked for the transaction |
| a voter | `Check` in [`authz`](../authz) | `app.action`, and `app.granted` |
| a query | the tracer in [`postgres`](../postgres), by its name in `db/queries` | |
| a job | `RunOnce` in [`jobs`](../jobs) | which try it was |
| a command | `traced` in `internal/cli/traces.go` | |

## What is left out

- **Helpers, and an action that uses no transaction.** For every function, build with `go build -cover` and run with
  `GOCOVERDIR` set.
- **`Can`,** which asks a voter for each row of a list.
- **The stream of [live updates](../live),** which lasts as long as the page is open.
- **Anything that was asked, sent, or stored.** A step has names, files, and times. It has the pattern of a route and
  not the address, the name of a query and not its arguments, and the type of an error and not its text. Keep it so: the
  service keeps a copy, and a value may be a personal detail.

If several transactions of one request run at the same time, a voter's answer is shown under the handler, as it is not known
which of them asked. An action that asks its voter before it opens the transaction shows the voter beside it.

## In production

Traces go over OTLP to the service that has the [metrics](../metrics/README.md) and the logs, with the same settings:

| Variable | |
|---|---|
| `OTEL_EXPORTER_OTLP_ENDPOINT`, `OTEL_EXPORTER_OTLP_HEADERS` | send logs, metrics, and traces to this service |
| `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` | send traces here instead. Nothing else is needed for traces alone |
| `OTEL_TRACES_EXPORTER=none` | send no traces |
| `OTEL_TRACES_SAMPLER=parentbased_traceidratio`, `OTEL_TRACES_SAMPLER_ARG=0.1` | send a tenth of them. Services charge by the amount |

With none of them, nothing is recorded. If the service cannot be reached, the work goes on: the server writes
`logs, metrics or traces not sent` to its own log, and a command says so with `--verbose`.

There, a step's file is `code.file.path` and `code.line.number`, and the methods that led to an action are `code.stacktrace`.
The SQL is only sent by its name.

## Adding a step

For a call to another service, use `Call`:

```go
ctx, done := tracing.Call(ctx, "payments")
err := c.post(ctx, body)
done(err)
```
