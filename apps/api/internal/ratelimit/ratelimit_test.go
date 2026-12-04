package ratelimit

import (
	"testing"
	"time"
)

type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time { return c.now }

func TestAllowExhaustsBurstThenRefills(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1000, 0)}
	l := New(60, clock.Now) // 60 per minute = 1 per second, burst 60

	for i := 0; i < 60; i++ {
		if ok, _ := l.Allow("key-a"); !ok {
			t.Fatalf("request %d denied within burst", i+1)
		}
	}
	ok, retry := l.Allow("key-a")
	if ok {
		t.Fatal("61st request allowed")
	}
	if retry < 900*time.Millisecond || retry > time.Second {
		t.Fatalf("retry after %v, want about 1s", retry)
	}

	clock.now = clock.now.Add(time.Second)
	if ok, _ := l.Allow("key-a"); !ok {
		t.Fatal("request denied after one token refilled")
	}
	if ok, _ := l.Allow("key-a"); ok {
		t.Fatal("second request allowed after only one token refilled")
	}
}

func TestAllowIsPerKey(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1000, 0)}
	l := New(2, clock.Now)
	l.Allow("a")
	l.Allow("a")
	if ok, _ := l.Allow("a"); ok {
		t.Fatal("key a not limited")
	}
	if ok, _ := l.Allow("b"); !ok {
		t.Fatal("key b affected by key a")
	}
}

func TestZeroLimitDisablesLimiting(t *testing.T) {
	l := New(0, nil)
	for i := 0; i < 1000; i++ {
		if ok, _ := l.Allow("a"); !ok {
			t.Fatal("disabled limiter denied a request")
		}
	}
}

func TestIdleBucketsAreDropped(t *testing.T) {
	clock := &fakeClock{now: time.Unix(1000, 0)}
	l := New(5, clock.Now)
	l.Allow("gone")
	clock.now = clock.now.Add(time.Hour)
	l.Allow("other")
	if n := l.size(); n != 1 {
		t.Fatalf("buckets after sweep: %d, want 1", n)
	}
}
