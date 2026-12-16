package tasks

import (
	"math"
	"testing"
	"time"
)

// TestHoursToDurationDoesNotOverflow checks that hours far beyond what the database stores are cut
// to its limit instead of wrapping around to a negative Duration.
func TestHoursToDurationDoesNotOverflow(t *testing.T) {
	limit := hoursToDuration(maxHours)

	for _, hours := range []float64{1e300, math.MaxFloat64, math.Inf(1), 1e12} {
		if got := hoursToDuration(hours); got != limit {
			t.Errorf("hoursToDuration(%v) = %v, want %v", hours, got, limit)
		}
	}

	if got := hoursToDuration(-1e300); got != -limit {
		t.Errorf("hoursToDuration(-1e300) = %v, want %v", got, -limit)
	}

	if got := hoursToDuration(1.5); got != 90*time.Minute {
		t.Errorf("hoursToDuration(1.5) = %v, want 1h30m", got)
	}
}
