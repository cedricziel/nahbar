package ratelimit

import (
	"testing"
	"time"
)

func TestFailureLimiterBlocksAfterMaxFailuresInWindow(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1000, 0)}
	l := NewFailureLimiter(3, 15*time.Minute, clock.Now)

	for i := 0; i < 3; i++ {
		if blocked, _ := l.Blocked("k"); blocked {
			t.Fatalf("blocked after %d failures", i)
		}
		l.Fail("k")
		clock.now = clock.now.Add(time.Minute)
	}
	blocked, retry := l.Blocked("k")
	if !blocked {
		t.Fatal("not blocked after 3 failures")
	}
	// The oldest failure was 3 minutes ago, so it leaves the window in 12.
	if retry != 12*time.Minute {
		t.Fatalf("retry after %v, want 12m", retry)
	}

	clock.now = clock.now.Add(12 * time.Minute)
	if blocked, _ := l.Blocked("k"); blocked {
		t.Fatal("still blocked once the oldest failure left the window")
	}
}

func TestFailureLimiterResetAndIsolation(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1000, 0)}
	l := NewFailureLimiter(2, time.Minute, clock.Now)
	l.Fail("a")
	l.Fail("a")
	l.Fail("b")
	if blocked, _ := l.Blocked("b"); blocked {
		t.Fatal("key b affected by key a")
	}
	l.Reset("a")
	if blocked, _ := l.Blocked("a"); blocked {
		t.Fatal("still blocked after reset")
	}
}

func TestFailureLimiterDisabledAndSweep(t *testing.T) {
	off := NewFailureLimiter(0, time.Minute, nil)
	for i := 0; i < 100; i++ {
		off.Fail("a")
	}
	if blocked, _ := off.Blocked("a"); blocked {
		t.Fatal("disabled limiter blocked")
	}

	clock := &fakeClock{now: time.Unix(1000, 0)}
	l := NewFailureLimiter(5, time.Minute, clock.Now)
	l.Fail("gone")
	clock.now = clock.now.Add(time.Hour)
	l.Fail("other")
	if n := l.size(); n != 1 {
		t.Fatalf("entries after sweep: %d, want 1", n)
	}
}
