package limit

import (
	"testing"
	"time"
)

func TestLimit(t *testing.T) {
	now := time.Now()
	l := New(2, time.Minute)
	l.now = func() time.Time { return now }
	for i, want := range []bool{true, true, false, false} {
		if got := l.Take("a"); got != want {
			t.Errorf("try %d: %v", i+1, got)
		}
	}
	if !l.Take("b") {
		t.Error("one key's tries count against another")
	}
	now = now.Add(time.Minute)
	if !l.Take("a") {
		t.Error("still refused after the window")
	}
	l.Take("a")
	l.Forget("a")
	if !l.Take("a") {
		t.Error("still refused after being forgotten")
	}
	now = now.Add(2 * time.Minute)
	l.Take("c")
	if len(l.tries) != 1 {
		t.Errorf("%d keys kept; old ones should be cleared", len(l.tries))
	}
}
