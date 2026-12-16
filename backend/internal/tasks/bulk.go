package tasks

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// maxBulkIDs is the most tasks one bulk request may name, so a single request stays a small
// transaction. The API schema has the same limit.
const maxBulkIDs = 200

// checkBulkIDs checks the IDs of a bulk request: there must be at least one, no more than
// maxBulkIDs, and none twice.
func checkBulkIDs(ids []uuid.UUID) error {
	if len(ids) == 0 {
		return invalid("Name at least one task.")
	}

	if len(ids) > maxBulkIDs {
		return invalid("Name at most %d tasks at once, but %d were given.", maxBulkIDs, len(ids))
	}

	seen := make(map[uuid.UUID]bool, len(ids))

	for _, id := range ids {
		if seen[id] {
			return invalid("The task %s is named more than once.", id)
		}

		seen[id] = true
	}

	return nil
}

// lockTasks locks the rows of the tasks inside the transaction, so nothing else changes them
// until it ends, and returns a not-found error naming the first ID that is not a task of the
// workspace. The rows are locked in ID order, so two bulk requests cannot wait for each other.
func lockTasks(ctx context.Context, tx pgx.Tx, workspaceID uuid.UUID, ids []uuid.UUID) error {
	rows, err := tx.Query(ctx,
		`SELECT id FROM tasks
		WHERE workspace_id = $1 AND deleted_at IS NULL AND id = ANY($2::uuid[])
		ORDER BY id FOR UPDATE`,
		workspaceID, uuidStrings(ids),
	)
	if err != nil {
		return fmt.Errorf("lock the tasks: %w", err)
	}

	found, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return fmt.Errorf("read the locked tasks: %w", err)
	}

	if len(found) == len(ids) {
		return nil
	}

	exist := make(map[uuid.UUID]bool, len(found))
	for _, id := range found {
		exist[id] = true
	}

	for _, id := range ids {
		if !exist[id] {
			return notFound("The task %s does not exist.", id)
		}
	}

	return errors.New("lock the tasks: fewer rows than IDs, yet none is missing")
}

// BulkDeleteTasks removes many tasks, each with its subtasks and what belongs to them, as
// DeleteTask does for one. It is all or nothing: when any ID is not a task of the workspace,
// nothing is removed.
func (s *Service) BulkDeleteTasks(ctx context.Context, workspaceID uuid.UUID, ids []uuid.UUID) error {
	err := checkBulkIDs(ids)
	if err != nil {
		return err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin the bulk task delete: %w", err)
	}

	// Rolling back after a commit is a no-op, so this only cleans up when an error returns early.
	defer func() { _ = tx.Rollback(ctx) }()

	err = lockTasks(ctx, tx, workspaceID, ids)
	if err != nil {
		return err
	}

	err = deleteTasks(ctx, tx, workspaceID, ids)
	if err != nil {
		return err
	}

	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("commit the bulk task delete: %w", err)
	}

	return nil
}
