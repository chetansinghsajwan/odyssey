package finance

import (
	"math"
	"testing"
	"time"
)

// TestAddMinorRefusesOverflow checks that a sum that does not fit an int64 is an error and not a
// wrapped number.
func TestAddMinorRefusesOverflow(t *testing.T) {
	sum, err := addMinor(math.MaxInt64-1, 1)
	if err != nil || sum != math.MaxInt64 {
		t.Errorf("addMinor(max-1, 1) = %d, %v, want the maximum", sum, err)
	}

	_, err = addMinor(math.MaxInt64, 1)
	if err == nil {
		t.Error("addMinor(max, 1) succeeded, want an overflow error")
	}

	start := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)
	rows := []reportRow{
		{start: start, kind: Expense, totalMinor: math.MaxInt64},
		{start: start, kind: Expense, totalMinor: 1},
	}

	_, err = fillBuckets([]time.Time{start}, rows)
	if err == nil {
		t.Error("fillBuckets summed past the maximum without an error")
	}
}
