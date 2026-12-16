// Package ratelimit limits how often one key, such as a client address or an email, may do
// something. It keeps its counters in memory, so each server instance counts on its own.
package ratelimit

import (
	"sync"
	"time"
)

// bucket is the allowance of one key: tokens left, counted at the time of the last request.
type bucket struct {
	tokens float64
	last   time.Time
}

// Limiter is a token bucket per key. A key starts with burst tokens, spends one per request and
// earns one back every interval. It is safe for concurrent use.
//
// shortcut: counters are per instance and the map is swept lazily, so a flood of distinct keys
// holds memory until it goes idle. Move to a shared store when the service runs on many instances.
type Limiter struct {
	// burst is the most tokens a key holds.
	burst float64

	// interval is the time a key needs to earn one token back.
	interval time.Duration

	// now returns the current time. Tests replace it.
	now func() time.Time

	// mu guards buckets and lastSweep.
	mu        sync.Mutex
	buckets   map[string]*bucket
	lastSweep time.Time
}

// New returns a Limiter that allows burst requests at once and one more every interval.
func New(burst int, interval time.Duration) *Limiter {
	return &Limiter{
		burst:    float64(burst),
		interval: interval,
		now:      time.Now,
		buckets:  make(map[string]*bucket),
	}
}

// Allow reports whether the key may do one more thing now, and counts it when it may.
func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.sweep(now)

	b, found := l.buckets[key]
	if !found {
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}

	b.tokens = min(l.burst, b.tokens+float64(now.Sub(b.last))/float64(l.interval))
	b.last = now

	if b.tokens < 1 {
		return false
	}

	b.tokens--

	return true
}

// sweep drops the keys that have earned all their tokens back, because a new key looks the same.
// It runs at most once per full refill, so the cost of each request stays small. The caller holds
// the lock.
func (l *Limiter) sweep(now time.Time) {
	refill := time.Duration(l.burst) * l.interval
	if now.Sub(l.lastSweep) < refill {
		return
	}

	l.lastSweep = now

	for key, b := range l.buckets {
		if now.Sub(b.last) >= refill {
			delete(l.buckets, key)
		}
	}
}

// Len returns how many keys the limiter remembers.
func (l *Limiter) Len() int {
	l.mu.Lock()
	defer l.mu.Unlock()

	return len(l.buckets)
}
