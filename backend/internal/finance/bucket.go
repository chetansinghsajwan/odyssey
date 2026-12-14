package finance

import (
	"time"
)

// Granularity is the size of a report bucket.
type Granularity string

// The sizes of a report bucket.
const (
	// ByDay makes one bucket for each day.
	ByDay Granularity = "day"

	// ByMonth makes one bucket for each calendar month.
	ByMonth Granularity = "month"
)

// The longest range a report covers, so one request cannot ask for years of empty buckets.
const (
	maxReportDays   = 366
	maxReportMonths = 60
)

// bucketStart returns the first date of the bucket a date falls in.
func bucketStart(granularity Granularity, date time.Time) time.Time {
	if granularity == ByMonth {
		return time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, time.UTC)
	}

	return dateOnly(date)
}

// bucketStarts returns the first date of every bucket from the bucket of from to the bucket of to,
// oldest first, and rejects a range that is backwards or too long.
func bucketStarts(granularity Granularity, from, to time.Time) ([]time.Time, error) {
	from, to = dateOnly(from), dateOnly(to)

	if to.Before(from) {
		return nil, invalid("The report range ends before it starts.")
	}

	switch granularity {
	case ByDay:
		return dayStarts(from, to)
	case ByMonth:
		return monthStarts(from, to)
	}

	return nil, invalid("The granularity must be day or month.")
}

// dayStarts returns every date from from to to, and rejects more than maxReportDays.
func dayStarts(from, to time.Time) ([]time.Time, error) {
	dayCount := int(to.Sub(from).Hours()/24) + 1
	if dayCount > maxReportDays {
		return nil, invalid("A report by day covers at most %d days.", maxReportDays)
	}

	starts := make([]time.Time, 0, dayCount)
	for date := from; !date.After(to); date = date.AddDate(0, 0, 1) {
		starts = append(starts, date)
	}

	return starts, nil
}

// monthStarts returns the first of every month from the month of from to the month of to, and
// rejects more than maxReportMonths.
func monthStarts(from, to time.Time) ([]time.Time, error) {
	first, last := bucketStart(ByMonth, from), bucketStart(ByMonth, to)

	monthCount := (last.Year()-first.Year())*12 + int(last.Month()) - int(first.Month()) + 1
	if monthCount > maxReportMonths {
		return nil, invalid("A report by month covers at most %d months.", maxReportMonths)
	}

	starts := make([]time.Time, 0, monthCount)
	for date := first; !date.After(last); date = date.AddDate(0, 1, 0) {
		starts = append(starts, date)
	}

	return starts, nil
}
