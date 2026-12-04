package ratelimit

import (
	"sync"
	"time"
)

// FailureLimiter allows a key max attempts within a sliding window, e.g.
// logins. An attempt is reserved before the work starts, so concurrent
// requests cannot overshoot the limit, and refunded when the work succeeds, so
// only failures stay on the books. State lives in process memory and is lost on
// restart; with several API instances each one counts on its own.
type FailureLimiter struct {
	max    int
	window time.Duration
	now    func() time.Time

	mu        sync.Mutex
	attempts  map[string][]time.Time
	lastSweep time.Time
}

// NewFailureLimiter returns a limiter. max <= 0 disables it. A nil clock uses time.Now.
func NewFailureLimiter(max int, window time.Duration, now func() time.Time) *FailureLimiter {
	if now == nil {
		now = time.Now
	}
	return &FailureLimiter{max: max, window: window, now: now, attempts: map[string][]time.Time{}}
}

// Take reserves one attempt for key. When the budget is used up it reports
// ok=false and how long until the oldest attempt leaves the window. Otherwise
// the returned refund gives the attempt back, for work that succeeded.
func (l *FailureLimiter) Take(key string) (refund func(), retry time.Duration, ok bool) {
	if l.max <= 0 {
		return func() {}, 0, true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.sweep(now)
	recent := l.prune(key, now)
	if len(recent) >= l.max {
		return nil, recent[0].Add(l.window).Sub(now), false
	}
	l.attempts[key] = append(recent, now)
	return func() { l.refund(key, now) }, 0, true
}

// Reset forgets all attempts of key, e.g. after a successful login.
func (l *FailureLimiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, key)
}

func (l *FailureLimiter) refund(key string, at time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	times := l.attempts[key]
	for i, t := range times {
		if t.Equal(at) {
			l.attempts[key] = append(times[:i:i], times[i+1:]...)
			break
		}
	}
	if len(l.attempts[key]) == 0 {
		delete(l.attempts, key)
	}
}

// prune drops attempts older than the window and returns the remaining ones.
func (l *FailureLimiter) prune(key string, now time.Time) []time.Time {
	times := l.attempts[key]
	keep := 0
	for keep < len(times) && now.Sub(times[keep]) >= l.window {
		keep++
	}
	if keep == len(times) {
		delete(l.attempts, key)
		return nil
	}
	times = times[keep:]
	l.attempts[key] = times
	return times
}

// sweep drops keys whose attempts all left the window.
func (l *FailureLimiter) sweep(now time.Time) {
	if now.Sub(l.lastSweep) < sweepInterval {
		return
	}
	l.lastSweep = now
	for key := range l.attempts {
		l.prune(key, now)
	}
}

func (l *FailureLimiter) size() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.attempts)
}
