package schedule

import (
	"fmt"
	"time"
)

// WorkBetween returns how much working time there is from start to end. It is the opposite of
// EndFrom: it is used when the end is pinned and the duration follows from it.
func (c Calendar) WorkBetween(start, end time.Time) (time.Duration, error) {
	if end.Before(start) {
		return 0, fmt.Errorf("the end %s is before the start %s", end, start)
	}

	var total time.Duration

	date := DateOf(start, c.Location)
	last := DateOf(end, c.Location)

	for range maxSearchDays {
		for _, window := range c.windows(date) {
			from := later(window.Start, start)
			to := earlier(window.End, end)

			if from.Before(to) {
				total += to.Sub(from)
			}
		}

		if date == last {
			return total, nil
		}

		date = nextDate(date, c.Location)
	}

	return 0, fmt.Errorf("the range from %s to %s is longer than %d days", start, end, maxSearchDays)
}

// earlier returns the earlier of two moments.
func earlier(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}

	return b
}
