# limit

*In Symfony: RateLimiter.*

Slows down guessing: so many tries, for so long, for each key. Signing in uses
it, by address and by email.

```go
if !s.resets.Take(email) {
	return domain.ErrTooMany // 429
}
```

It is a sliding window: for each key it keeps the times of the recent tries, and
`Take` says no once there are too many. `Forget` clears a key after a success.

It counts in memory, which is a good start and needs no other service. A restart
forgets, and each instance counts for itself, so three instances allow up to three
times as many tries. If that matters to you, keep the counts in Postgres or Redis
behind the same two methods.
