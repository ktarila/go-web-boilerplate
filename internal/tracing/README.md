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
- **Queries** has each query once, with how often it ran, its values, and how many rows it had. One that ran five times or more
  may be in a loop. **Explain** asks Postgres how it does the query, and says of each table that is read from end to end whether an
  index fits. With few rows Postgres ignores an index, so it asks a second time with that made dear. A query that only reads is run
  again for its real times. One that writes is not: `EXPLAIN` runs in a transaction that cannot write, and is rolled back.
- **N+1?** in the bar means that, or that the page made a request for each row of a list.
- **Security** has what the route needs, who called it and the roles they hold, then each voter's answer: the action, the
  type of record and the reason. With no voter in it, only the route decides who may make that request. **Button** is the answers of `Can`,
  counted, such as 48 yes and 2 no, with the reasons: this is why a button is not on the page.
- **Changes** has the rows it wrote, each column before and after, from the audit log. A table without the `app.audit` trigger is not there.
- **Request** has the filters, the JSON that was sent, and the answer with its size.
- **Jobs** has the jobs and emails it queued, each with its tries. Press a try to see it, and from there what started it.
- **Notifications** has who was told what, in the app and by email, and why something was not emailed.
- **Logs** has the lines that the request or the job wrote to the log, debug lines included, with their fields and where they
  were written. Warnings are also counted in the bar.
- **On the left** are the requests of this page, of the pages before, and the jobs. They can be filtered by route and status, or to
  the slow and the failed. The tab keeps its newest 50, so neither a reload nor a new server loses them. What a query's Explain and the
  Request tab need is only in the server, and is gone once it starts again.
- **Copy for Claude** copies all of it as text, for Claude or a bug report. It may have personal details of the sample data in it.

**Secrets are hidden,** by their names: a value, field or column called something like `password`, `token` or `hash` is shown as `(hidden)`, and
so is the text of an email, which may have a link that signs somebody in. `Secret` in `values.go` has the names. Add to it if a new secret is called
something else.

**So is what the audit log hides:** a column in the second argument of its table's `app.audit` trigger is hidden in the values of every query
that names the table, and in the plan that Explain prints. Nothing says which table a field of a request or an answer is for, so there a
name is hidden only if every audited table that has it hides it: a `title` that one table hides and another shows can be read.

**For a command,** add `--trace`, as in `app user:list --trace`. It prints the tree to stderr.

The toolbar is in [`frontend/src/dev`](../../frontend/src/dev), which is left out of what is built. `Recent` keeps the newest
100 traces in the memory of the server, and `internal/server/toolbar.go` serves them at `/api/dev/traces`. Only
this computer may ask for them, and only by a name of its own such as `localhost`, as a line of the log may hold anything. With `APP_ENV=prod` nothing is kept, and the address does not exist.

The shared modules record the steps, so **a new feature needs nothing**:

| Step | Recorded by | Also says |
|---|---|---|
| the route | `Trace` in [`middleware`](../server/middleware) | the status, and `app.request_id`, which is in the [request log](../server/middleware/README.md#the-request-log); `app.gate.needs`, `app.gate.holds` and `app.gate.allowed`: the roles it asks for and those held |
| the handler | `build` in [`server`](../server) | |
| an action | `Read` and `InTx` in [`postgres`](../postgres) | `app.writes`, and the line that asked for the transaction |
| a voter | `Check` in [`authz`](../authz) | `app.action`, `app.record`, the type of record, and `app.granted` |
| people told | `Send` in [`notify`](../notify), `Enqueue` in [`mail`](../mail) | on the request or job: `app.notified` and `app.emailed`, how many people |
| a query | the tracer in [`postgres`](../postgres), by its name in `db/queries` | `db.response.returned_rows` |
| a job | `RunOnce` in [`jobs`](../jobs) | `app.job.id`, and which try it was |
| a job or an email queued | `Enqueue` in [`jobs`](../jobs) and [`mail`](../mail) | on the request or job: `app.jobs.queued`, the ids |
| a request to another service, such as a model, file storage or a payment provider | `Outgoing` in `outgoing.go`, under every `http.Client` | the method, the host and the status |
| an email sent | `SendNext` in [`mail`](../mail), as a job called `email` | the call to the mail server |
| a command | `traced` in `internal/cli/traces.go` | |

## What is left out

- **Helpers, and an action that uses no transaction.** For every function, build with `go build -cover` and run with
  `GOCOVERDIR` set.
- **`Can`,** which asks a voter for each row of a list. The toolbar counts the answers, and production has none.
- **The stream of [live updates](../live),** which lasts as long as the page is open.
- **Anything that was asked, sent, or stored.** A step has names, files, and times. It has the pattern of a route and
  not the address, the name of a query and not its arguments, the type of an error and not its text, and how many people
  were told and not who. Keep it so: the
  service keeps a copy, and a value may be a personal detail.

If several transactions of one request run at the same time, a voter's answer is shown under the handler, as it is not known
which of them asked. An action that asks its voter before it opens the transaction shows the voter beside it.

**Write a line with its context,** as in `logger.WarnContext(ctx, "…")`. With `logger.Warn`, nothing can tell which request it is
from. In production, the context also puts the `trace_id` on the line that the monitoring service gets, which leads from one to
the other. The line of the request log is written when the trace is over, and has the `request_id` that the trace has.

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

**From a request to its jobs:** take an id from `app.jobs.queued` and look for the trace with that `app.job.id`. In Grafana's
TraceQL, that is `{ span.app.job.id = "01a2…" }`.

## Nothing calls it by hand

A step that has to be asked for is one that somebody forgets. So each kind of step is recorded once, in the shared module that
all of that kind go through, and `TestFeaturesDoNotTrace` in `internal/arch_test.go` fails if a feature imports this package.

- **A request to another service** needs nothing. Write an ordinary `http.Client`, or use a library: this package puts itself under
  `http.DefaultTransport`, which both use, and the step gets the name of the method of yours that asked. Pass the request its `ctx`.
- **A library with a sender of its own,** as the one for file storage has, is given one wrapped in `tracing.Outgoing`, where it is set up.
- **Something that is not HTTP,** as the mail server is, uses `tracing.Call` in the one module that talks to it, which is then added to
  `tracers` in `internal/arch_test.go`.
