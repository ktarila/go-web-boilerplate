# server/middleware

*In Symfony: kernel events: `kernel.request`, `kernel.response`, `kernel.exception`.*

What every request passes through, before any route.

A middleware is a function that takes a handler and returns a handler. It does
something, calls the next, and may do something afterwards. One function covers
what in Symfony needs a `kernel.request` and a `kernel.response` subscriber.

| | |
|---|---|
| `RequestID` | gives the request an id, sent back and logged |
| `RequestLog` | a line in the log for each one |
| `Recover` | turns a panic into a 500 (`kernel.exception`) |
| `SecureHeaders` | what the browser may load, and other limits |

There are no priorities. `server.go` lists them and the first is the outermost, so
the order is what you read.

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

**To add one:** write it here and add it to the `Chain` in `server.go`. Business
rules do not belong here: a command or a job never passes through.
