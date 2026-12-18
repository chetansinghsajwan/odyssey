package habits

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// List returns the user's habits of the workspace, oldest first, each with the days it was done
// from the first day to the last day, both included.
func (s *Service) List(ctx context.Context, workspaceID, userID uuid.UUID, from, to time.Time) ([]Habit, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, name, created_at
		FROM habits
		WHERE workspace_id = $1 AND owner_id = $2 AND deleted_at IS NULL
		ORDER BY created_at, id`,
		workspaceID, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list the habits: %w", err)
	}
	defer rows.Close()

	list := []Habit{}
	index := map[uuid.UUID]int{}

	for rows.Next() {
		habit := Habit{DoneOn: []time.Time{}}

		err = rows.Scan(&habit.ID, &habit.Name, &habit.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("read a habit: %w", err)
		}

		index[habit.ID] = len(list)
		list = append(list, habit)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("list the habits: %w", err)
	}

	checks, err := s.pool.Query(ctx,
		`SELECT c.habit_id, c.day
		FROM habit_checks c
		JOIN habits h ON h.id = c.habit_id
		WHERE h.workspace_id = $1 AND h.owner_id = $2 AND h.deleted_at IS NULL
			AND c.day BETWEEN $3 AND $4
		ORDER BY c.day`,
		workspaceID, userID, from, to,
	)
	if err != nil {
		return nil, fmt.Errorf("list the ticks: %w", err)
	}
	defer checks.Close()

	for checks.Next() {
		var (
			habitID uuid.UUID
			day     time.Time
		)

		err = checks.Scan(&habitID, &day)
		if err != nil {
			return nil, fmt.Errorf("read a tick: %w", err)
		}

		i := index[habitID]
		list[i].DoneOn = append(list[i].DoneOn, day)
	}

	err = checks.Err()
	if err != nil {
		return nil, fmt.Errorf("list the ticks: %w", err)
	}

	return list, nil
}
