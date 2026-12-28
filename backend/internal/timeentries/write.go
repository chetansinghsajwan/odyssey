package timeentries

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/chetansinghsajwan/odyssey/backend/internal/dbx"

	"github.com/google/uuid"
)

const (
	// maxDescriptionLength is the most characters a description has. The API schema has the same limit.
	maxDescriptionLength = 500

	// maxDurationSeconds is the longest an entry can be: a day. The API schema has the same limit.
	maxDurationSeconds = 24 * 60 * 60
)

// checkDescription trims a description and checks its length.
func checkDescription(description string) (string, error) {
	description = strings.TrimSpace(description)

	if utf8.RuneCountInString(description) > maxDescriptionLength {
		return "", invalid("A description must be at most %d characters.", maxDescriptionLength)
	}

	return description, nil
}

// checkTask fails unless the task, when there is one, exists in the workspace.
func (s *Service) checkTask(ctx context.Context, workspaceID uuid.UUID, taskID *uuid.UUID) error {
	if taskID == nil {
		return nil
	}

	found, err := dbx.Exists(ctx, s.pool,
		`SELECT EXISTS (SELECT 1 FROM tasks WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL)`,
		*taskID, workspaceID,
	)
	if err != nil {
		return err
	}

	if !found {
		return notFound("The task does not exist.")
	}

	return nil
}

// checkProject fails unless the project, when there is one, is a live project of the workspace.
// It share-locks the project's row until the transaction ends, so the project cannot be deleted
// before the entry that names it is written.
func checkProject(ctx context.Context, q dbx.Querier, workspaceID uuid.UUID, projectID *uuid.UUID) error {
	if projectID == nil {
		return nil
	}

	var locked uuid.UUID

	err := q.QueryRow(ctx,
		`SELECT id FROM projects WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL FOR SHARE`,
		*projectID, workspaceID,
	).Scan(&locked)
	if dbx.IsNoRows(err) {
		return invalid("The project does not exist in this workspace.")
	}

	if err != nil {
		return fmt.Errorf("check the project: %w", err)
	}

	return nil
}

// checkInput checks an entry input and returns it with the description trimmed.
func (s *Service) checkInput(ctx context.Context, workspaceID uuid.UUID, in EntryInput) (EntryInput, error) {
	description, err := checkDescription(in.Description)
	if err != nil {
		return in, err
	}

	in.Description = description

	if in.DurationSeconds < 1 || in.DurationSeconds > maxDurationSeconds {
		return in, invalid("A duration must be between a second and 24 hours.")
	}

	return in, s.checkTask(ctx, workspaceID, in.TaskID)
}

// Create adds a finished entry for the user in the workspace.
func (s *Service) Create(ctx context.Context, workspaceID, userID uuid.UUID, in EntryInput) (Entry, error) {
	in, err := s.checkInput(ctx, workspaceID, in)
	if err != nil {
		return Entry{}, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Entry{}, fmt.Errorf("begin adding the time entry: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	err = checkProject(ctx, tx, workspaceID, in.ProjectID)
	if err != nil {
		return Entry{}, err
	}

	entry, err := scanEntry(tx.QueryRow(ctx,
		`INSERT INTO time_entries (workspace_id, user_id, task_id, project_id, description, started_at, duration)
		VALUES ($1, $2, $3, $4, $5, $6, $7::bigint * interval '1 second')
		RETURNING `+entryColumns,
		workspaceID, userID, in.TaskID, in.ProjectID, in.Description, in.StartedAt, in.DurationSeconds,
	))
	if err != nil {
		return Entry{}, fmt.Errorf("insert the time entry: %w", err)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return Entry{}, fmt.Errorf("commit adding the time entry: %w", err)
	}

	return entry, nil
}

// Start begins the timer for the user. A timer that already runs is stopped first, because a
// user has one timer at a time.
func (s *Service) Start(ctx context.Context, workspaceID, userID uuid.UUID, in StartInput) (Entry, error) {
	description, err := checkDescription(in.Description)
	if err != nil {
		return Entry{}, err
	}

	err = s.checkTask(ctx, workspaceID, in.TaskID)
	if err != nil {
		return Entry{}, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Entry{}, fmt.Errorf("begin starting the timer: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	err = checkProject(ctx, tx, workspaceID, in.ProjectID)
	if err != nil {
		return Entry{}, err
	}

	_, err = tx.Exec(ctx, stopSQL+` WHERE user_id = $1 AND is_running AND deleted_at IS NULL`, userID)
	if err != nil {
		return Entry{}, fmt.Errorf("stop the running timer: %w", err)
	}

	entry, err := scanEntry(tx.QueryRow(ctx,
		`INSERT INTO time_entries (workspace_id, user_id, task_id, project_id, description, started_at, is_running)
		VALUES ($1, $2, $3, $4, $5, now(), TRUE)
		RETURNING `+entryColumns,
		workspaceID, userID, in.TaskID, in.ProjectID, description,
	))
	if dbx.IsUniqueViolation(err) {
		return Entry{}, conflict("A timer is already starting. Try again.")
	}

	if err != nil {
		return Entry{}, fmt.Errorf("insert the running timer: %w", err)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return Entry{}, fmt.Errorf("commit starting the timer: %w", err)
	}

	return entry, nil
}

// stopSQL is the start of the statement that stops a running timer: it fills the duration from
// the clock and clears the flag. A WHERE clause follows.
const stopSQL = `UPDATE time_entries SET is_running = FALSE, duration = GREATEST(now() - started_at, interval '1 second')`

// Stop ends the running timer of the user and fills its duration.
func (s *Service) Stop(ctx context.Context, workspaceID, userID, entryID uuid.UUID) (Entry, error) {
	entry, err := scanEntry(s.pool.QueryRow(ctx,
		stopSQL+` WHERE id = $1 AND workspace_id = $2 AND user_id = $3 AND is_running AND deleted_at IS NULL
		RETURNING `+entryColumns,
		entryID, workspaceID, userID,
	))
	if dbx.IsNoRows(err) {
		return Entry{}, conflict("That entry is not a running timer.")
	}

	if err != nil {
		return Entry{}, fmt.Errorf("stop the timer: %w", err)
	}

	return entry, nil
}

// Update replaces the task, project, description, start and duration of one of the user's finished
// entries. A running timer is changed by stopping it.
func (s *Service) Update(ctx context.Context, workspaceID, userID, entryID uuid.UUID, in EntryInput) (Entry, error) {
	in, err := s.checkInput(ctx, workspaceID, in)
	if err != nil {
		return Entry{}, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Entry{}, fmt.Errorf("begin updating the time entry: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	err = checkProject(ctx, tx, workspaceID, in.ProjectID)
	if err != nil {
		return Entry{}, err
	}

	entry, err := scanEntry(tx.QueryRow(ctx,
		`UPDATE time_entries
		SET task_id = $4, project_id = $5, description = $6, started_at = $7,
			duration = $8::bigint * interval '1 second'
		WHERE id = $1 AND workspace_id = $2 AND user_id = $3 AND NOT is_running AND deleted_at IS NULL
		RETURNING `+entryColumns,
		entryID, workspaceID, userID, in.TaskID, in.ProjectID, in.Description, in.StartedAt, in.DurationSeconds,
	))
	if dbx.IsNoRows(err) {
		return Entry{}, notFound("The entry does not exist, or its timer is still running.")
	}

	if err != nil {
		return Entry{}, fmt.Errorf("update the time entry: %w", err)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return Entry{}, fmt.Errorf("commit updating the time entry: %w", err)
	}

	return entry, nil
}

// Delete removes one of the user's entries, running or not.
func (s *Service) Delete(ctx context.Context, workspaceID, userID, entryID uuid.UUID) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE time_entries SET deleted_at = now()
		WHERE id = $1 AND workspace_id = $2 AND user_id = $3 AND deleted_at IS NULL`,
		entryID, workspaceID, userID,
	)
	if err != nil {
		return fmt.Errorf("delete the time entry: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return notFound("The entry does not exist.")
	}

	return nil
}
