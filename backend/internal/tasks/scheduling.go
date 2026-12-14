package tasks

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/chetansinghsajwan/odyssey/backend/internal/schedule"
)

// loadCalendar builds the working calendar for work done by an assignee in a workspace. It uses the
// assignee's own working week when they have one and the workspace's default week otherwise, the
// workspace's holidays, and the assignee's leaves. With no assignee it uses the default week and
// no leaves.
func (s *Service) loadCalendar(ctx context.Context, workspaceID uuid.UUID, assigneeID *uuid.UUID) (schedule.Calendar, error) {
	var zone string

	err := s.pool.QueryRow(ctx,
		`SELECT time_zone FROM workspaces WHERE id = $1 AND deleted_at IS NULL`,
		workspaceID,
	).Scan(&zone)
	if err != nil {
		return schedule.Calendar{}, fmt.Errorf("read the workspace time zone: %w", err)
	}

	location, err := time.LoadLocation(zone)
	if err != nil {
		return schedule.Calendar{}, fmt.Errorf("load the time zone %q of workspace %s: %w", zone, workspaceID, err)
	}

	week, err := s.loadWeek(ctx, workspaceID, assigneeID)
	if err != nil {
		return schedule.Calendar{}, err
	}

	holidays, err := s.loadHolidays(ctx, workspaceID)
	if err != nil {
		return schedule.Calendar{}, err
	}

	var leaves []schedule.Interval

	if assigneeID != nil {
		leaves, err = s.loadLeaves(ctx, workspaceID, *assigneeID)
		if err != nil {
			return schedule.Calendar{}, err
		}
	}

	return schedule.Calendar{Location: location, Week: week, Holidays: holidays, Leaves: leaves}, nil
}

// loadWeek reads the working week of the assignee, falling back to the workspace default.
func (s *Service) loadWeek(ctx context.Context, workspaceID uuid.UUID, assigneeID *uuid.UUID) (map[time.Weekday]schedule.WorkingDay, error) {
	if assigneeID != nil {
		week, err := s.readWeek(ctx, workspaceID, assigneeID)
		if err != nil {
			return nil, err
		}

		if len(week) > 0 {
			return week, nil
		}
	}

	return s.readWeek(ctx, workspaceID, nil)
}

// readWeek reads one working week: a member's override when userID is set, the workspace default
// when it is nil.
func (s *Service) readWeek(ctx context.Context, workspaceID uuid.UUID, userID *uuid.UUID) (map[time.Weekday]schedule.WorkingDay, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT d.weekday, d.start_time, d.working_hours::float8
		FROM working_weeks AS w
		INNER JOIN working_week_days AS d ON d.working_week_id = w.id
		WHERE w.workspace_id = $1 AND w.user_id IS NOT DISTINCT FROM $2
			AND w.deleted_at IS NULL AND d.deleted_at IS NULL`,
		workspaceID, userID,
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
func (s *Service) loadHolidays(ctx context.Context, workspaceID uuid.UUID) (map[schedule.Date]bool, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT holiday_date FROM holidays WHERE workspace_id = $1 AND deleted_at IS NULL`,
		workspaceID,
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
func (s *Service) loadLeaves(ctx context.Context, workspaceID, userID uuid.UUID) ([]schedule.Interval, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT starts_at, ends_at FROM leaves
		WHERE workspace_id = $1 AND user_id = $2 AND deleted_at IS NULL`,
		workspaceID, userID,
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
func (s *Service) applySchedule(ctx context.Context, workspaceID uuid.UUID, in *TaskInput) error {
	if in.StartsAt == nil {
		return nil
	}

	if in.IsEndPinned && in.EndsAt == nil {
		return invalid("A pinned end needs an end time.")
	}

	if in.EndsAt != nil && in.EndsAt.Before(*in.StartsAt) {
		return invalid("The end must not be before the start.")
	}

	if in.DurationHours != nil && *in.DurationHours < 0 {
		return invalid("The duration must not be negative.")
	}

	pinned := in.IsEndPinned && in.EndsAt != nil
	if !pinned && in.DurationHours == nil {
		return nil
	}

	calendar, err := s.loadCalendar(ctx, workspaceID, in.AssigneeID)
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

// hoursToDuration converts hours of working time to a Duration, rounded to the second.
func hoursToDuration(hours float64) time.Duration {
	return time.Duration(math.Round(hours*3600)) * time.Second
}

// durationToHours converts a Duration to hours, rounded to two decimals, which is what the
// database column stores.
func durationToHours(duration time.Duration) float64 {
	return math.Round(duration.Hours()*100) / 100
}

// pgNoRows reports whether an error is "no rows", which a query that must find one row returns.
func pgNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}
