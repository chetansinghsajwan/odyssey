package ratelimit

import (
	"testing"
	"time"
)

// clock is a time source the test moves by hand.
type clock struct{ now time.Time }

func (c *clock) Now() time.Time { return c.now }

// newTestLimiter returns a limiter of 3 per minute with a clock the test controls.
func newTestLimiter() (*Limiter, *clock) {
	c := &clock{now: time.Date(2026, time.December, 16, 10, 0, 0, 0, time.UTC)}
	l := New(3, 20*time.Second)
	l.now = c.Now

	return l, c
}

// TestAllowSpendsTheBurstThenRefills checks the burst, that keys count apart, and the refill.
func TestAllowSpendsTheBurstThenRefills(t *testing.T) {
	l, c := newTestLimiter()

	for i := range 3 {
		if !l.Allow("a") {
			t.Fatalf("request %d of the burst was refused", i+1)
		}
	}

	if l.Allow("a") {
		t.Error("the fourth request was allowed")
	}

	if !l.Allow("b") {
		t.Error("another key was refused")
	}

	c.now = c.now.Add(10 * time.Second)

	if l.Allow("a") {
		t.Error("allowed after half an interval")
	}

	c.now = c.now.Add(10 * time.Second)

	if !l.Allow("a") {
		t.Error("refused after a full interval")
	}
}

// TestIdleKeysAreForgotten checks that the map does not grow forever.
func TestIdleKeysAreForgotten(t *testing.T) {
	l, c := newTestLimiter()

	for _, key := range []string{"a", "b", "c"} {
		l.Allow(key)
	}

	if l.Len() != 3 {
		t.Fatalf("Len = %d, want 3", l.Len())
	}

	c.now = c.now.Add(2 * time.Minute)
	l.Allow("d")

	if l.Len() != 1 {
		t.Errorf("Len after the idle time = %d, want only the new key", l.Len())
	}
}
