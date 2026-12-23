# limit

*In Symfony: RateLimiter.*

Slows down guessing: so many tries, for so long, for each key. Signing in uses
it, by address and by email.

```go
if !s.resets.Take(email) {
	return domain.ErrTooMany // 429
}
```

It counts in memory. A restart forgets, and two servers count separately. If that
matters to you, keep the counts in Postgres or Redis behind the same two methods.
