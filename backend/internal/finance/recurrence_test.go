package finance

import (
	"testing"
	"time"
)

// day returns a date at midnight UTC.
func day(year int, month time.Month, dayOfMonth int) time.Time {
	return time.Date(year, month, dayOfMonth, 0, 0, 0, 0, time.UTC)
}

// TestNextDueWeekly checks that a weekly rule moves 7 days, across a month end.
func TestNextDueWeekly(t *testing.T) {
	got := nextDue(Weekly, day(2026, time.December, 28), day(2026, time.December, 28))
	want := day(2027, time.January, 4)

	if !got.Equal(want) {
		t.Errorf("weekly = %s, want %s", got, want)
	}
}

// TestNextDueMonthlyKeepsTheAnchorDay checks the end-of-month clamping: 31 Jan, 28 Feb, 31 Mar,
// 30 Apr, and a year later a leap February.
func TestNextDueMonthlyKeepsTheAnchorDay(t *testing.T) {
	anchor := day(2027, time.January, 31)
	current := anchor

	want := []time.Time{
		day(2027, time.February, 28),
		day(2027, time.March, 31),
		day(2027, time.April, 30),
		day(2027, time.May, 31),
	}

	for i, expected := range want {
		current = nextDue(Monthly, anchor, current)
		if !current.Equal(expected) {
			t.Errorf("step %d = %s, want %s", i, current, expected)
		}
	}

	leap := nextDue(Monthly, day(2028, time.January, 31), day(2028, time.January, 31))
	if !leap.Equal(day(2028, time.February, 29)) {
		t.Errorf("leap February = %s, want 29 February 2028", leap)
	}
}

// TestNextDueMonthlyCrossesTheYear checks December to January.
func TestNextDueMonthlyCrossesTheYear(t *testing.T) {
	anchor := day(2026, time.December, 15)

	got := nextDue(Monthly, anchor, anchor)
	if !got.Equal(day(2027, time.January, 15)) {
		t.Errorf("December to January = %s", got)
	}
}

// TestNextDueYearlyHandlesLeapDay checks that a 29 February rule runs 28 February in a common
// year and returns to 29 February in the next leap year.
func TestNextDueYearlyHandlesLeapDay(t *testing.T) {
	anchor := day(2028, time.February, 29)
	current := anchor

	want := []time.Time{
		day(2029, time.February, 28),
		day(2030, time.February, 28),
		day(2031, time.February, 28),
		day(2032, time.February, 29),
	}

	for i, expected := range want {
		current = nextDue(Yearly, anchor, current)
		if !current.Equal(expected) {
			t.Errorf("year %d = %s, want %s", i, current, expected)
		}
	}
}

// TestNextDueYearlyOrdinary checks a plain yearly date.
func TestNextDueYearlyOrdinary(t *testing.T) {
	anchor := day(2026, time.August, 15)

	got := nextDue(Yearly, anchor, anchor)
	if !got.Equal(day(2027, time.August, 15)) {
		t.Errorf("yearly = %s", got)
	}
}
