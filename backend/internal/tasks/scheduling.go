package tasks

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/chetansinghsajwan/odyssey/backend/internal/dbx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/chetansinghsajwan/odyssey/backend/internal/schedule"
)

// calendars loads the working calendars of a workspace and keeps them, so a request that
// schedules many tasks reads the time zone, the holidays and each assignee's week and leaves once.
// It reads through q, which is the transaction of the request.
type calendars struct {
	// q is where the calendars are read from.
	q dbx.Querier

	// workspaceID is the workspace the calendars belong to.
	workspaceID uuid.UUID

	// location is the workspace's time zone, or nil before it is loaded.
	location *time.Location

	// holidays are the workspace's holidays, or nil before they are loaded.
	holidays map[schedule.Date]bool

	// byAssignee holds the calendars loaded so far. The key is the assignee, and uuid.Nil is the
	// calendar of a task with no assignee.
	byAssignee map[uuid.UUID]schedule.Calendar
}

// newCalendars returns an empty cache that reads from q.
func newCalendars(q dbx.Querier, workspaceID uuid.UUID) *calendars {
	return &calendars{q: q, workspaceID: workspaceID, byAssignee: map[uuid.UUID]schedule.Calendar{}}
}

// get returns the working calendar for work done by an assignee. It uses the assignee's own working
// week when they have one and the workspace's default week otherwise, the workspace's holidays,
// and the assignee's leaves. With no assignee it uses the default week and no leaves.
func (c *calendars) get(ctx context.Context, assigneeID *uuid.UUID) (schedule.Calendar, error) {
	key := uuid.Nil
	if assigneeID != nil {
		key = *assigneeID
	}

	calendar, ok := c.byAssignee[key]
	if ok {
		return calendar, nil
	}

	err := c.loadShared(ctx)
	if err != nil {
		return schedule.Calendar{}, err
	}

	week, err := c.loadWeek(ctx, assigneeID)
	if err != nil {
		return schedule.Calendar{}, err
	}

	var leaves []schedule.Interval

	if assigneeID != nil {
		leaves, err = c.loadLeaves(ctx, *assigneeID)
		if err != nil {
			return schedule.Calendar{}, err
		}
	}

	calendar = schedule.Calendar{Location: c.location, Week: week, Holidays: c.holidays, Leaves: leaves}
	c.byAssignee[key] = calendar

	return calendar, nil
}

// loadShared reads the time zone and the holidays, which every calendar of the workspace shares.
func (c *calendars) loadShared(ctx context.Context) error {
	if c.location != nil {
		return nil
	}

	var zone string

	err := c.q.QueryRow(ctx,
		`SELECT time_zone FROM workspaces WHERE id = $1 AND deleted_at IS NULL`,
		c.workspaceID,
	).Scan(&zone)
	if err != nil {
		return fmt.Errorf("read the workspace time zone: %w", err)
	}

	location, err := time.LoadLocation(zone)
	if err != nil {
		return fmt.Errorf("load the time zone %q of workspace %s: %w", zone, c.workspaceID, err)
	}

	holidays, err := c.loadHolidays(ctx)
	if err != nil {
		return err
	}

	c.location = location
	c.holidays = holidays

	return nil
}

// loadWeek reads the working week of the assignee, falling back to the workspace default.
func (c *calendars) loadWeek(ctx context.Context, assigneeID *uuid.UUID) (map[time.Weekday]schedule.WorkingDay, error) {
	if assigneeID != nil {
		week, err := c.readWeek(ctx, assigneeID)
		if err != nil {
			return nil, err
		}

		if len(week) > 0 {
			return week, nil
		}
	}

	return c.readWeek(ctx, nil)
}

// readWeek reads one working week: a member's override when userID is set, the workspace default
// when it is nil.
func (c *calendars) readWeek(ctx context.Context, userID *uuid.UUID) (map[time.Weekday]schedule.WorkingDay, error) {
	rows, err := c.q.Query(ctx,
		`SELECT d.weekday, d.start_time, d.working_hours::float8
		FROM working_weeks AS w
		INNER JOIN working_week_days AS d ON d.working_week_id = w.id
		WHERE w.workspace_id = $1 AND w.user_id IS NOT DISTINCT FROM $2
			AND w.deleted_at IS NULL AND d.deleted_at IS NULL`,
		c.workspaceID, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("read the working week: %w", err)
	}
	defer rows.Close()

	week := map[time.Weekday]schedule.WorkingDay{}

	for rows.Next() {
		var (
			weekday int16
			start   pgtype.Time
			hours   float64
		)

		err = rows.Scan(&weekday, &start, &hours)
		if err != nil {
			return nil, fmt.Errorf("read a working day: %w", err)
		}

		week[time.Weekday(weekday%7)] = schedule.WorkingDay{
			StartOffset: time.Duration(start.Microseconds) * time.Microsecond,
			Length:      hoursToDuration(hours),
		}
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("read the working week: %w", err)
	}

	return week, nil
}

// loadHolidays reads the workspace's holidays as dates.
func (c *calendars) loadHolidays(ctx context.Context) (map[schedule.Date]bool, error) {
	rows, err := c.q.Query(ctx,
		`SELECT holiday_date FROM holidays WHERE workspace_id = $1 AND deleted_at IS NULL`,
		c.workspaceID,
	)
	if err != nil {
		return nil, fmt.Errorf("read the holidays: %w", err)
	}
	defer rows.Close()

	holidays := map[schedule.Date]bool{}

	for rows.Next() {
		var day time.Time

		err = rows.Scan(&day)
		if err != nil {
			return nil, fmt.Errorf("read a holiday: %w", err)
		}

		holidays[schedule.Date{Year: day.Year(), Month: day.Month(), Day: day.Day()}] = true
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("read the holidays: %w", err)
	}

	return holidays, nil
}

// loadLeaves reads a user's leaves in a workspace.
func (c *calendars) loadLeaves(ctx context.Context, userID uuid.UUID) ([]schedule.Interval, error) {
	rows, err := c.q.Query(ctx,
		`SELECT starts_at, ends_at FROM leaves
		WHERE workspace_id = $1 AND user_id = $2 AND deleted_at IS NULL`,
		c.workspaceID, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("read the leaves: %w", err)
	}
	defer rows.Close()

	var leaves []schedule.Interval

	for rows.Next() {
		var leave schedule.Interval

		err = rows.Scan(&leave.Start, &leave.End)
		if err != nil {
			return nil, fmt.Errorf("read a leave: %w", err)
		}

		leaves = append(leaves, leave)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("read the leaves: %w", err)
	}

	return leaves, nil
}

// applySchedule fills in the part of a task's schedule that follows from the rest. When the end is
// pinned, the duration is the working time from the start to the end. When it is not, and there
// is a duration, the end is the moment that much working time after the start. A task with no
// start is stored as given.
func applySchedule(ctx context.Context, cache *calendars, in *TaskInput) error {
	if in.StartsAt == nil {
		return nil
	}

	if in.IsEndPinned && in.EndsAt == nil {
		return invalid("A pinned end needs an end time.")
	}

	if in.EndsAt != nil && in.EndsAt.Before(*in.StartsAt) {
		return invalid("The end must not be before the start.")
	}

	pinned := in.IsEndPinned && in.EndsAt != nil
	if !pinned && in.DurationHours == nil {
		return nil
	}

	calendar, err := cache.get(ctx, in.AssigneeID)
	if err != nil {
		return err
	}

	if pinned {
		work, err := calendar.WorkBetween(*in.StartsAt, *in.EndsAt)
		if err != nil {
			return invalid("The duration cannot be worked out: %s", err)
		}

		hours := durationToHours(work)
		in.DurationHours = &hours

		return nil
	}

	end, err := calendar.EndFrom(*in.StartsAt, hoursToDuration(*in.DurationHours))
	if errors.Is(err, schedule.ErrNoWorkingTime) {
		return invalid("There is no working time to schedule the task on. Check the working week.")
	}

	if err != nil {
		return fmt.Errorf("find the end of the task: %w", err)
	}

	in.EndsAt = &end
	in.IsEndPinned = false

	return nil
}

// hoursToDuration converts hours of working time to a Duration, rounded to the second. Hours
// beyond what the database stores are cut to that, so the conversion never overflows a Duration.
func hoursToDuration(hours float64) time.Duration {
	hours = math.Max(-maxHours, math.Min(maxHours, hours))

	return time.Duration(math.Round(hours*3600)) * time.Second
}

// durationToHours converts a Duration to hours, rounded to two decimals, which is what the
// database column stores.
func durationToHours(duration time.Duration) float64 {
	return math.Round(duration.Hours()*100) / 100
}
