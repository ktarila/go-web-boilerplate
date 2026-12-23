// Package limit slows down guessing. It counts in memory, so a restart
// forgets and each server counts for itself.
package limit

import (
	"sync"
	"time"
)

// Limiter allows so many tries for each key in a window of time.
type Limiter struct {
	max    int
	window time.Duration
	now    func() time.Time

	mu    sync.Mutex
	tries map[string][]time.Time
	swept time.Time
}

// New allows max tries in each window.
func New(max int, window time.Duration) *Limiter {
	return &Limiter{max: max, window: window, now: time.Now, tries: map[string][]time.Time{}}
}

// Take records a try and reports whether it is allowed.
func (l *Limiter) Take(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if now.Sub(l.swept) > l.window {
		for k := range l.tries {
			l.recent(k, now)
		}
		l.swept = now
	}
	recent := l.recent(key, now)
	if len(recent) >= l.max {
		return false
	}
	l.tries[key] = append(recent, now)
	return true
}

// Forget clears a key, after a success.
func (l *Limiter) Forget(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.tries, key)
}

func (l *Limiter) recent(key string, now time.Time) []time.Time {
	t := l.tries[key]
	for len(t) > 0 && now.Sub(t[0]) >= l.window {
		t = t[1:]
	}
	if len(t) == 0 {
		delete(l.tries, key)
		return nil
	}
	l.tries[key] = t
	return t
}
