// Package schedule does the working-day maths of a task: from a start and a duration in working
// hours it finds the end, and from a start and an end it finds the duration. It has no database
// or HTTP code, so it is easy to test.
package schedule

import (
	"errors"
	"time"
)

// maxSearchDays is how many days the maths looks ahead for working time. It turns a calendar with
// no working time left (every day a holiday or on leave) into an error and not an endless loop.
const maxSearchDays = 3660

// ErrNoWorkingTime means the calendar has no working time in the range that was searched, for
// example because the working week has no working days.
var ErrNoWorkingTime = errors.New("the calendar has no working time left to schedule on")

// Date is a calendar date with no time of day and no time zone.
type Date struct {
	// Year is the calendar year.
	Year int

	// Month is the calendar month.
	Month time.Month

	// Day is the day of the month.
	Day int
}

// Interval is a stretch of time from Start up to, but not including, End.
type Interval struct {
	// Start is the first moment of the interval.
	Start time.Time

	// End is the moment the interval ends.
	End time.Time
}

// WorkingDay is when work happens on one weekday.
type WorkingDay struct {
	// StartOffset is how long after local midnight the working day starts, for example 9 hours.
	StartOffset time.Duration

	// Length is how long the working day lasts, for example 8 hours.
	Length time.Duration
}

// Calendar says when a person can work. The working week repeats, and holidays and leaves take
// time out of it.
type Calendar struct {
	// Location is the time zone the working week is written in.
	Location *time.Location

	// Week maps each working weekday to its working day. A weekday that is missing is not a
	// working day.
	Week map[time.Weekday]WorkingDay

	// Holidays are whole days off for everyone.
	Holidays map[Date]bool

	// Leaves are stretches of time off for this person.
	Leaves []Interval
}

// DateOf returns the calendar date a moment falls on in the given time zone.
func DateOf(moment time.Time, location *time.Location) Date {
	year, month, day := moment.In(location).Date()

	return Date{Year: year, Month: month, Day: day}
}
