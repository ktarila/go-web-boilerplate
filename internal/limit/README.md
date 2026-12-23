# limit

*In Symfony: RateLimiter.*

This package limits the number of attempts for a key within a period. It is used for signing in and for
password reset emails, with the email address, the IP address, or both as the key.

```go
if !s.resets.Take(email) {
	return domain.ErrTooMany // 429
}
```

The limiter uses a sliding window. For each key, it stores the times of recent attempts, and `Take` returns
false when the maximum has been reached. `Forget` clears a key after a successful attempt.

The counts are stored in memory, which is a suitable starting point, as no additional service is required.
However, the counts are lost when the application restarts, and each instance keeps its own. For example, three
instances may allow up to three times as many attempts. If exact limits are required, the counts can be moved to
Postgres or Redis behind the same two methods.
