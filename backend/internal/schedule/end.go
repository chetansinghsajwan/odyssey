package schedule

import (
	"fmt"
	"time"
)

// EndFrom returns the moment a task ends when it starts at start and needs the given amount of
// working time. The clock runs only inside working time, so the end skips nights, days off,
// holidays and leaves. A task that starts outside working time begins at the next working moment.
// With no working time to do it returns the start itself.
func (c Calendar) EndFrom(start time.Time, work time.Duration) (time.Time, error) {
	if work < 0 {
		return time.Time{}, fmt.Errorf("the duration is %s: it must not be negative", work)
	}

	if work == 0 {
		return start, nil
	}

	remaining := work
	date := DateOf(start, c.Location)

	for range maxSearchDays {
		for _, window := range c.windows(date) {
			from := later(window.Start, start)
			if !from.Before(window.End) {
				continue
			}

			available := window.End.Sub(from)
			if remaining <= available {
				return from.Add(remaining), nil
			}

			remaining -= available
		}

		date = nextDate(date, c.Location)
	}

	return time.Time{}, ErrNoWorkingTime
}

// later returns the later of two moments.
func later(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}

	return b
}
