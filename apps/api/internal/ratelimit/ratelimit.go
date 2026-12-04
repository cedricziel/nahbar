// Package ratelimit implements an in-memory token bucket per key.
package ratelimit

import (
	"math"
	"sync"
	"time"
)

// An empty bucket refills completely in one minute, whatever the limit.
const (
	fullRefill    = time.Minute
	sweepInterval = time.Minute
)

type bucket struct {
	tokens float64
	last   time.Time
}

// Limiter allows perMinute requests per key in steady state and bursts of up
// to perMinute. State lives in process memory and is lost on restart; with
// several API instances each one enforces its own budget.
type Limiter struct {
	perMinute float64
	now       func() time.Time

	mu        sync.Mutex
	buckets   map[string]*bucket
	lastSweep time.Time
}

// New returns a limiter. perMinute <= 0 disables limiting. A nil clock uses time.Now.
func New(perMinute int, now func() time.Time) *Limiter {
	if now == nil {
		now = time.Now
	}
	return &Limiter{perMinute: float64(perMinute), now: now, buckets: map[string]*bucket{}}
}

// Allow takes one token for key. When none is left it reports how long until one is.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	if l.perMinute <= 0 {
		return true, 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.sweep(now)
	ratePerSecond := l.perMinute / 60
	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{tokens: l.perMinute, last: now}
		l.buckets[key] = b
	}
	b.tokens = math.Min(l.perMinute, b.tokens+now.Sub(b.last).Seconds()*ratePerSecond)
	b.last = now
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	return false, time.Duration((1 - b.tokens) / ratePerSecond * float64(time.Second))
}

// sweep drops buckets that would be full again, so revoked keys do not pile up.
func (l *Limiter) sweep(now time.Time) {
	if now.Sub(l.lastSweep) < sweepInterval {
		return
	}
	l.lastSweep = now
	for key, b := range l.buckets {
		if now.Sub(b.last) >= fullRefill {
			delete(l.buckets, key)
		}
	}
}

func (l *Limiter) size() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.buckets)
}
