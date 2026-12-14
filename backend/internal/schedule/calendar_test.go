package schedule_test

import (
	"errors"
	"testing"
	"time"

	"github.com/chetansinghsajwan/odyssey/backend/internal/schedule"
)

// weekdays are Monday to Friday, the days of the usual working week.
var weekdays = []time.Weekday{
	time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday,
}

// newCalendar returns a calendar in the given zone where each of the days works from 09:00 for 8
// hours.
func newCalendar(t *testing.T, zone string, days []time.Weekday) schedule.Calendar {
	t.Helper()

	location, err := time.LoadLocation(zone)
	if err != nil {
		t.Fatalf("load %s: %v", zone, err)
	}

	week := map[time.Weekday]schedule.WorkingDay{}
	for _, day := range days {
		week[day] = schedule.WorkingDay{StartOffset: 9 * time.Hour, Length: 8 * time.Hour}
	}

	return schedule.Calendar{Location: location, Week: week}
}

// at returns a moment in the calendar's time zone.
func at(c schedule.Calendar, year int, month time.Month, day, hour, minute int) time.Time {
	return time.Date(year, month, day, hour, minute, 0, 0, c.Location)
}

// December 2026: Monday the 14th, Friday the 18th, Saturday the 19th, Monday the 21st.

// TestEndFrom checks the end for a range of starts and durations.
func TestEndFrom(t *testing.T) {
	c := newCalendar(t, "Asia/Kolkata", weekdays)

	cases := []struct {
		name  string
		start time.Time
		work  time.Duration
		want  time.Time
	}{
		{"design example: 16h from Monday 09:00 ends Tuesday 17:00", at(c, 2026, 12, 14, 9, 0), 16 * time.Hour, at(c, 2026, 12, 15, 17, 0)},
		{"inside the day", at(c, 2026, 12, 14, 10, 30), 2 * time.Hour, at(c, 2026, 12, 14, 12, 30)},
		{"fills the day exactly", at(c, 2026, 12, 14, 9, 0), 8 * time.Hour, at(c, 2026, 12, 14, 17, 0)},
		{"runs into the next day", at(c, 2026, 12, 14, 15, 0), 4 * time.Hour, at(c, 2026, 12, 15, 11, 0)},
		{"skips the weekend", at(c, 2026, 12, 18, 16, 0), 4 * time.Hour, at(c, 2026, 12, 21, 12, 0)},
		{"starts before the day", at(c, 2026, 12, 14, 6, 0), 1 * time.Hour, at(c, 2026, 12, 14, 10, 0)},
		{"starts after the day", at(c, 2026, 12, 14, 19, 0), 1 * time.Hour, at(c, 2026, 12, 15, 10, 0)},
		{"starts on a Saturday", at(c, 2026, 12, 19, 11, 0), 2 * time.Hour, at(c, 2026, 12, 21, 11, 0)},
		{"no work ends at the start", at(c, 2026, 12, 19, 11, 0), 0, at(c, 2026, 12, 19, 11, 0)},
		{"half hours", at(c, 2026, 12, 14, 9, 0), 90 * time.Minute, at(c, 2026, 12, 14, 10, 30)},
	}

	for _, tc := range cases {
		got, err := c.EndFrom(tc.start, tc.work)
		if err != nil {
			t.Errorf("%s: %v", tc.name, err)

			continue
		}

		if !got.Equal(tc.want) {
			t.Errorf("%s: end = %s, want %s", tc.name, got, tc.want)
		}
	}
}

// TestEndFromSkipsHolidays checks that a holiday is a day off for everyone.
func TestEndFromSkipsHolidays(t *testing.T) {
	c := newCalendar(t, "Asia/Kolkata", weekdays)
	c.Holidays = map[schedule.Date]bool{{Year: 2026, Month: time.December, Day: 15}: true}

	got, err := c.EndFrom(at(c, 2026, 12, 14, 9, 0), 16*time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	// Monday gives 8 hours, Tuesday is a holiday, Wednesday gives the other 8.
	if want := at(c, 2026, 12, 16, 17, 0); !got.Equal(want) {
		t.Fatalf("end = %s, want %s", got, want)
	}
}

// TestEndFromSkipsLeaves checks that a leave in the middle of a day splits the working time, and
// that a leave over a whole day skips it.
func TestEndFromSkipsLeaves(t *testing.T) {
	c := newCalendar(t, "Asia/Kolkata", weekdays)
	c.Leaves = []schedule.Interval{
		{Start: at(c, 2026, 12, 14, 12, 0), End: at(c, 2026, 12, 14, 14, 0)},
		{Start: at(c, 2026, 12, 15, 0, 0), End: at(c, 2026, 12, 16, 0, 0)},
	}

	got, err := c.EndFrom(at(c, 2026, 12, 14, 9, 0), 8*time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	// Monday has 3 hours before the leave and 3 after it, and Tuesday is on leave, so the last 2
	// hours are on Wednesday morning.
	if want := at(c, 2026, 12, 16, 11, 0); !got.Equal(want) {
		t.Fatalf("end = %s, want %s", got, want)
	}
}

// TestEndFromKeepsLocalTimeAcrossAClockChange checks that a working day starts at the same local
// time on the day the clocks change. Europe/London moved to summer time on 29 March 2026, a Sunday,
// so Monday the 30th is the first day after the change.
func TestEndFromKeepsLocalTimeAcrossAClockChange(t *testing.T) {
	c := newCalendar(t, "Europe/London", weekdays)

	got, err := c.EndFrom(at(c, 2026, 3, 27, 9, 0), 16*time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	// Friday gives 8 hours and Monday gives the other 8, ending at 17:00 local time on Monday.
	if want := at(c, 2026, 3, 30, 17, 0); !got.Equal(want) {
		t.Fatalf("end = %s, want %s", got, want)
	}
}

// TestEndFromErrors checks the cases that cannot be scheduled.
func TestEndFromErrors(t *testing.T) {
	c := newCalendar(t, "Asia/Kolkata", nil)

	_, err := c.EndFrom(at(c, 2026, 12, 14, 9, 0), time.Hour)
	if !errors.Is(err, schedule.ErrNoWorkingTime) {
		t.Errorf("no working days: err = %v, want %v", err, schedule.ErrNoWorkingTime)
	}

	c = newCalendar(t, "Asia/Kolkata", weekdays)

	_, err = c.EndFrom(at(c, 2026, 12, 14, 9, 0), -time.Hour)
	if err == nil {
		t.Error("negative duration: err = nil, want an error")
	}
}

// TestWorkBetween checks the working time between two moments.
func TestWorkBetween(t *testing.T) {
	c := newCalendar(t, "Asia/Kolkata", weekdays)

	cases := []struct {
		name       string
		start, end time.Time
		want       time.Duration
	}{
		{"same day", at(c, 2026, 12, 14, 10, 0), at(c, 2026, 12, 14, 13, 0), 3 * time.Hour},
		{"two full days", at(c, 2026, 12, 14, 9, 0), at(c, 2026, 12, 15, 17, 0), 16 * time.Hour},
		{"over a weekend", at(c, 2026, 12, 18, 16, 0), at(c, 2026, 12, 21, 12, 0), 4 * time.Hour},
		{"outside working time", at(c, 2026, 12, 14, 18, 0), at(c, 2026, 12, 14, 23, 0), 0},
		{"zero length", at(c, 2026, 12, 14, 10, 0), at(c, 2026, 12, 14, 10, 0), 0},
	}

	for _, tc := range cases {
		got, err := c.WorkBetween(tc.start, tc.end)
		if err != nil {
			t.Errorf("%s: %v", tc.name, err)

			continue
		}

		if got != tc.want {
			t.Errorf("%s: work = %s, want %s", tc.name, got, tc.want)
		}
	}

	_, err := c.WorkBetween(at(c, 2026, 12, 15, 9, 0), at(c, 2026, 12, 14, 9, 0))
	if err == nil {
		t.Error("end before start: err = nil, want an error")
	}
}

// TestWorkBetweenIsTheInverseOfEndFrom checks that the duration of a computed end is the duration
// that was asked for, with a holiday and a leave in the way.
func TestWorkBetweenIsTheInverseOfEndFrom(t *testing.T) {
	c := newCalendar(t, "Asia/Kolkata", weekdays)
	c.Holidays = map[schedule.Date]bool{{Year: 2026, Month: time.December, Day: 16}: true}
	c.Leaves = []schedule.Interval{{Start: at(c, 2026, 12, 15, 11, 0), End: at(c, 2026, 12, 15, 13, 0)}}

	start := at(c, 2026, 12, 14, 10, 0)

	for _, work := range []time.Duration{time.Hour, 5 * time.Hour, 13 * time.Hour, 40 * time.Hour} {
		end, err := c.EndFrom(start, work)
		if err != nil {
			t.Fatalf("EndFrom(%s): %v", work, err)
		}

		got, err := c.WorkBetween(start, end)
		if err != nil {
			t.Fatalf("WorkBetween: %v", err)
		}

		if got != work {
			t.Errorf("WorkBetween(EndFrom(%s)) = %s, want %s", work, got, work)
		}
	}
}
