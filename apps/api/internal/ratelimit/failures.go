package ratelimit

import (
	"sync"
	"time"
)

// FailureLimiter blocks a key once it caused max failures within a sliding
// window, e.g. failed logins. State lives in process memory and is lost on
// restart; with several API instances each one counts on its own.
type FailureLimiter struct {
	max    int
	window time.Duration
	now    func() time.Time

	mu        sync.Mutex
	failures  map[string][]time.Time
	lastSweep time.Time
}

// NewFailureLimiter returns a limiter. max <= 0 disables it. A nil clock uses time.Now.
func NewFailureLimiter(max int, window time.Duration, now func() time.Time) *FailureLimiter {
	if now == nil {
		now = time.Now
	}
	return &FailureLimiter{max: max, window: window, now: now, failures: map[string][]time.Time{}}
}

// Blocked reports whether key reached the failure limit and, if so, how long
// until its oldest failure leaves the window and one more attempt is allowed.
func (l *FailureLimiter) Blocked(key string) (bool, time.Duration) {
	if l.max <= 0 {
		return false, 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	recent := l.prune(key, now)
	if len(recent) < l.max {
		return false, 0
	}
	return true, recent[0].Add(l.window).Sub(now)
}

// Fail records one failure for key.
func (l *FailureLimiter) Fail(key string) {
	if l.max <= 0 {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.sweep(now)
	l.failures[key] = append(l.prune(key, now), now)
}

// Reset forgets the failures of key, e.g. after a successful login.
func (l *FailureLimiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.failures, key)
}

// prune drops failures older than the window and returns the remaining ones.
func (l *FailureLimiter) prune(key string, now time.Time) []time.Time {
	times := l.failures[key]
	keep := 0
	for keep < len(times) && now.Sub(times[keep]) >= l.window {
		keep++
	}
	if keep == len(times) {
		delete(l.failures, key)
		return nil
	}
	times = times[keep:]
	l.failures[key] = times
	return times
}

// sweep drops keys whose failures all left the window.
func (l *FailureLimiter) sweep(now time.Time) {
	if now.Sub(l.lastSweep) < sweepInterval {
		return
	}
	l.lastSweep = now
	for key := range l.failures {
		l.prune(key, now)
	}
}

func (l *FailureLimiter) size() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.failures)
}
