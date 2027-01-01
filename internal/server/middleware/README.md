# server/middleware

*In Symfony: kernel events, such as `kernel.request`, `kernel.response`, and `kernel.exception`.*

This package contains the code that runs for every request, before the router.

A middleware is a function that takes a handler and returns another handler. It can run code before and after it calls the
next handler, so one middleware can do the work of a `kernel.request` and a `kernel.response` subscriber.

| | |
|---|---|
| `RequestID` | assigns an ID to the request, which is returned to the caller and logged |
| `RequestLog` | writes one line to the log for each request, with the number of its queries and their time |
| `Measure` | reports each request to the [metrics](../../metrics/README.md), under its route |
| `Recover` | converts a panic into a 500 response (`kernel.exception`) |
| `SecureHeaders` | sets the Content Security Policy and similar headers |

Middleware has no priorities. The order is given by the list in `server.go`, and the first item is the outermost.

```go
func Timed(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			next.ServeHTTP(w, r)
			logger.Info("took", "ms", time.Since(start).Milliseconds())
		})
	}
}
```

**To add a middleware:** write it in this package, and add it to the `Chain` in `server.go`. Business rules belong in a
module, as commands and jobs do not pass through the middleware.

A middleware listed after `Measure` has to pass on the request it was given. The router notes the route on the request, and
`Measure` cannot read it from a copy made with `r.WithContext`. `internal/server/metrics_test.go` fails if this happens.

## The request log

```
msg=request request_id=1f0c-9a2e-77b1 method=GET path=/api/v1/users status=200 ms=41 queries=3 db_ms=29
```

A `queries` that grows with the number of rows on the page is a query inside a loop. `db_ms` also includes the time taken
to begin and commit, which are not counted as queries.

`make dev ARGS=--verbose` also writes a line for each query of a request, with its name in `db/queries`. The arguments are
never written, as they can be personal details.

The `request_id` is also in the [trace](../../tracing/README.md) of the request, as `app.request_id`. The trace shows which
methods ran, and in which files.
