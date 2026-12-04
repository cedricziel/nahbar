package ratelimit

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestFailureLimiterAllowsMaxAttemptsInWindow(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1000, 0)}
	l := NewFailureLimiter(3, 15*time.Minute, clock.Now)

	for i := 0; i < 3; i++ {
		if _, _, ok := l.Take("k"); !ok {
			t.Fatalf("attempt %d denied within the limit", i+1)
		}
		clock.now = clock.now.Add(time.Minute)
	}
	_, retry, ok := l.Take("k")
	if ok {
		t.Fatal("4th attempt allowed")
	}
	// The oldest attempt was 3 minutes ago, so it leaves the window in 12.
	if retry != 12*time.Minute {
		t.Fatalf("retry after %v, want 12m", retry)
	}

	clock.now = clock.now.Add(12 * time.Minute)
	if _, _, ok := l.Take("k"); !ok {
		t.Fatal("still blocked once the oldest attempt left the window")
	}
}

func TestFailureLimiterRefundResetAndIsolation(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1000, 0)}
	l := NewFailureLimiter(2, time.Minute, clock.Now)

	// A refunded attempt (successful login) does not use up the budget.
	for i := 0; i < 5; i++ {
		refund, _, ok := l.Take("a")
		if !ok {
			t.Fatalf("refunded attempt %d denied", i+1)
		}
		refund()
	}
	l.Take("a")
	l.Take("a")
	if _, _, ok := l.Take("a"); ok {
		t.Fatal("key a not limited after two kept attempts")
	}
	if _, _, ok := l.Take("b"); !ok {
		t.Fatal("key b affected by key a")
	}
	l.Reset("a")
	if _, _, ok := l.Take("a"); !ok {
		t.Fatal("still blocked after reset")
	}
}

func TestFailureLimiterReservesAtomically(t *testing.T) {
	l := NewFailureLimiter(10, time.Minute, nil)
	var allowed atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, _, ok := l.Take("burst"); ok {
				allowed.Add(1)
			}
		}()
	}
	wg.Wait()
	if got := allowed.Load(); got != 10 {
		t.Fatalf("%d concurrent attempts allowed, want exactly 10", got)
	}
}

func TestFailureLimiterDisabledAndSweep(t *testing.T) {
	off := NewFailureLimiter(0, time.Minute, nil)
	for i := 0; i < 100; i++ {
		if _, _, ok := off.Take("a"); !ok {
			t.Fatal("disabled limiter blocked")
		}
	}

	clock := &fakeClock{now: time.Unix(1000, 0)}
	l := NewFailureLimiter(5, time.Minute, clock.Now)
	l.Take("gone")
	clock.now = clock.now.Add(time.Hour)
	l.Take("other")
	if n := l.size(); n != 1 {
		t.Fatalf("entries after sweep: %d, want 1", n)
	}
}
