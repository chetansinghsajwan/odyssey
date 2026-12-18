package habits

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/chetansinghsajwan/odyssey/backend/internal/dbx"

	"github.com/google/uuid"
)

// maxNameLength is the most characters a habit name has. The API schema has the same limit.
const maxNameLength = 100

// checkName trims a habit name and checks it.
func checkName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", invalid("The habit needs a name.")
	}

	if utf8.RuneCountInString(name) > maxNameLength {
		return "", invalid("The habit name must be at most %d characters.", maxNameLength)
	}

	return name, nil
}

// Create adds a habit for the user.
func (s *Service) Create(ctx context.Context, workspaceID, userID uuid.UUID, name string) (Habit, error) {
	name, err := checkName(name)
	if err != nil {
		return Habit{}, err
	}

	habit := Habit{Name: name, DoneOn: []time.Time{}}

	err = s.pool.QueryRow(ctx,
		`INSERT INTO habits (workspace_id, owner_id, name) VALUES ($1, $2, $3) RETURNING id, created_at`,
		workspaceID, userID, name,
	).Scan(&habit.ID, &habit.CreatedAt)
	if dbx.IsUniqueViolation(err) {
		return Habit{}, conflict("You already have a habit named %q.", name)
	}

	if err != nil {
		return Habit{}, fmt.Errorf("insert the habit: %w", err)
	}

	return habit, nil
}

// Rename changes the name of one of the user's habits.
func (s *Service) Rename(ctx context.Context, workspaceID, userID, habitID uuid.UUID, name string) error {
	name, err := checkName(name)
	if err != nil {
		return err
	}

	tag, err := s.pool.Exec(ctx,
		`UPDATE habits SET name = $4
		WHERE id = $1 AND workspace_id = $2 AND owner_id = $3 AND deleted_at IS NULL`,
		habitID, workspaceID, userID, name,
	)
	if dbx.IsUniqueViolation(err) {
		return conflict("You already have a habit named %q.", name)
	}

	if err != nil {
		return fmt.Errorf("rename the habit: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return notFound("The habit does not exist.")
	}

	return nil
}

// Delete removes one of the user's habits. Its ticks stay in the database and are never read.
func (s *Service) Delete(ctx context.Context, workspaceID, userID, habitID uuid.UUID) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE habits SET deleted_at = now()
		WHERE id = $1 AND workspace_id = $2 AND owner_id = $3 AND deleted_at IS NULL`,
		habitID, workspaceID, userID,
	)
	if err != nil {
		return fmt.Errorf("delete the habit: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return notFound("The habit does not exist.")
	}

	return nil
}

// Tick marks one of the user's habits as done on a day. Ticking a day twice changes nothing.
func (s *Service) Tick(ctx context.Context, workspaceID, userID, habitID uuid.UUID, day time.Time) error {
	tag, err := s.pool.Exec(ctx,
		`INSERT INTO habit_checks (habit_id, day)
		SELECT id, $4 FROM habits
		WHERE id = $1 AND workspace_id = $2 AND owner_id = $3 AND deleted_at IS NULL
		ON CONFLICT DO NOTHING`,
		habitID, workspaceID, userID, day,
	)
	if err != nil {
		return fmt.Errorf("tick the habit: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return s.requireHabit(ctx, workspaceID, userID, habitID)
	}

	return nil
}

// Untick removes the done mark of one of the user's habits on a day. Unticking a day that was not
// ticked changes nothing.
func (s *Service) Untick(ctx context.Context, workspaceID, userID, habitID uuid.UUID, day time.Time) error {
	err := s.requireHabit(ctx, workspaceID, userID, habitID)
	if err != nil {
		return err
	}

	_, err = s.pool.Exec(ctx, `DELETE FROM habit_checks WHERE habit_id = $1 AND day = $2`, habitID, day)
	if err != nil {
		return fmt.Errorf("untick the habit: %w", err)
	}

	return nil
}

// requireHabit returns a not-found error unless the habit is a live one of the user.
func (s *Service) requireHabit(ctx context.Context, workspaceID, userID, habitID uuid.UUID) error {
	found, err := dbx.Exists(ctx, s.pool,
		`SELECT EXISTS (
			SELECT 1 FROM habits WHERE id = $1 AND workspace_id = $2 AND owner_id = $3 AND deleted_at IS NULL
		)`,
		habitID, workspaceID, userID,
	)
	if err != nil {
		return fmt.Errorf("check the habit: %w", err)
	}

	if !found {
		return notFound("The habit does not exist.")
	}

	return nil
}
