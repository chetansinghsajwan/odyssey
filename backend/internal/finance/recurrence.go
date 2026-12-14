package finance

import "time"

// Frequency says how often a recurring rule repeats.
type Frequency string

// The frequencies a rule can have.
const (
	// Weekly repeats every 7 days.
	Weekly Frequency = "weekly"

	// Monthly repeats on the same day of every month.
	Monthly Frequency = "monthly"

	// Yearly repeats on the same day of the same month every year.
	Yearly Frequency = "yearly"
)

// valid reports whether the frequency is one of the known ones.
func (f Frequency) valid() bool {
	switch f {
	case Weekly, Monthly, Yearly:
		return true
	}

	return false
}

// dateOnly returns the calendar date of a moment as midnight UTC, which is how this package holds
// a date.
func dateOnly(moment time.Time) time.Time {
	return time.Date(moment.Year(), moment.Month(), moment.Day(), 0, 0, 0, 0, time.UTC)
}

// daysInMonth returns how many days a month has.
func daysInMonth(year int, month time.Month) int {
	// Day 0 of the next month is the last day of this one.
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// nextDue returns the occurrence of a rule that follows the date after, which is one of the rule's
// own occurrences. The anchor is the date the rule started on. A monthly or yearly rule goes back
// to the anchor's day when it can, so a rule that started on 31 January runs 28 February, 31 March
// and does not stay on the 28th, and one that started on 29 February runs 28 February in a common
// year and 29 February in a leap year.
func nextDue(frequency Frequency, anchor, after time.Time) time.Time {
	switch frequency {
	case Weekly:
		return dateOnly(after).AddDate(0, 0, 7)
	case Monthly:
		monthIndex := after.Year()*12 + int(after.Month()) - 1 + 1
		year, month := monthIndex/12, time.Month(monthIndex%12+1)

		return time.Date(year, month, min(anchor.Day(), daysInMonth(year, month)), 0, 0, 0, 0, time.UTC)
	case Yearly:
		year := after.Year() + 1

		return time.Date(year, anchor.Month(), min(anchor.Day(), daysInMonth(year, anchor.Month())), 0, 0, 0, 0, time.UTC)
	}

	panic("finance: nextDue called with a frequency that was not checked: " + string(frequency))
}
