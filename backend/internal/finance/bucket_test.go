package finance

import (
	"errors"
	"testing"
	"time"
)

// TestBucketStartsByDay checks that every day is listed, ends included.
func TestBucketStartsByDay(t *testing.T) {
	starts, err := bucketStarts(ByDay, day(2026, time.December, 30), day(2027, time.January, 2))
	if err != nil || len(starts) != 4 {
		t.Fatalf("bucketStarts = %v, %v, want 4 days", starts, err)
	}

	if !starts[0].Equal(day(2026, time.December, 30)) || !starts[3].Equal(day(2027, time.January, 2)) {
		t.Errorf("starts = %v", starts)
	}
}

// TestBucketStartsByMonthKeysTheFirst checks that a mid-month range starts at the first of the
// month and that months are consecutive across a year end.
func TestBucketStartsByMonthKeysTheFirst(t *testing.T) {
	starts, err := bucketStarts(ByMonth, day(2026, time.November, 20), day(2027, time.January, 5))
	if err != nil || len(starts) != 3 {
		t.Fatalf("bucketStarts = %v, %v, want 3 months", starts, err)
	}

	want := []time.Time{day(2026, time.November, 1), day(2026, time.December, 1), day(2027, time.January, 1)}
	for i := range want {
		if !starts[i].Equal(want[i]) {
			t.Errorf("start %d = %s, want %s", i, starts[i], want[i])
		}
	}
}

// TestBucketStartsLimits checks the range limits and a backwards range.
func TestBucketStartsLimits(t *testing.T) {
	start := day(2026, time.January, 1)

	_, err := bucketStarts(ByDay, start, start.AddDate(0, 0, 365))
	if err != nil {
		t.Errorf("366 days: err = %v, want none", err)
	}

	cases := []struct {
		name        string
		granularity Granularity
		to          time.Time
	}{
		{"367 days", ByDay, start.AddDate(0, 0, 366)},
		{"61 months", ByMonth, start.AddDate(0, 60, 0)},
		{"backwards", ByDay, start.AddDate(0, 0, -1)},
		{"unknown", Granularity("week"), start},
	}

	for _, c := range cases {
		_, err = bucketStarts(c.granularity, start, c.to)

		var financeErr *Error
		if !errors.As(err, &financeErr) || financeErr.Kind != KindInvalid {
			t.Errorf("%s: err = %v, want an invalid error", c.name, err)
		}
	}

	_, err = bucketStarts(ByMonth, start, start.AddDate(0, 59, 0))
	if err != nil {
		t.Errorf("60 months: err = %v, want none", err)
	}
}
