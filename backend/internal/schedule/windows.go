package schedule

import "time"

// nextDate returns the calendar date after the given one.
func nextDate(date Date, location *time.Location) Date {
	midday := time.Date(date.Year, date.Month, date.Day, 12, 0, 0, 0, location)

	return DateOf(midday.AddDate(0, 0, 1), location)
}

// windows returns the working time of one date as a list of intervals in order. A holiday, a day
// that is not in the working week and a day fully on leave give an empty list. A leave in the
// middle of the day splits the working day into two intervals.
func (c Calendar) windows(date Date) []Interval {
	if c.Holidays[date] {
		return nil
	}

	midnight := time.Date(date.Year, date.Month, date.Day, 0, 0, 0, 0, c.Location)

	day, isWorkingDay := c.Week[midnight.Weekday()]
	if !isWorkingDay || day.Length <= 0 {
		return nil
	}

	// The start is built from the date and the offset in local time, not by adding the offset to
	// midnight, so a day with a clock change still starts at the same local time.
	hours := int(day.StartOffset / time.Hour)
	minutes := int(day.StartOffset%time.Hour) / int(time.Minute)
	start := time.Date(date.Year, date.Month, date.Day, hours, minutes, 0, 0, c.Location)

	remaining := []Interval{{Start: start, End: start.Add(day.Length)}}

	for _, leave := range c.Leaves {
		remaining = subtract(remaining, leave)
	}

	return remaining
}

// subtract removes the cut interval from each interval in the list and returns what is left.
func subtract(intervals []Interval, cut Interval) []Interval {
	var left []Interval

	for _, interval := range intervals {
		overlaps := cut.Start.Before(interval.End) && cut.End.After(interval.Start)
		if !overlaps {
			left = append(left, interval)

			continue
		}

		if interval.Start.Before(cut.Start) {
			left = append(left, Interval{Start: interval.Start, End: cut.Start})
		}

		if cut.End.Before(interval.End) {
			left = append(left, Interval{Start: cut.End, End: interval.End})
		}
	}

	return left
}
