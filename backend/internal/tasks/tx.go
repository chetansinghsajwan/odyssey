package tasks

import (
	"context"
	"fmt"

	"github.com/chetansinghsajwan/odyssey/backend/internal/dbx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// lockWorkspace locks the workspace's row inside the transaction until it ends. Every change that
// checks something and then writes on the strength of it (a loop, a parent, a status that must be
// unused) takes this lock first, so two such changes in one workspace run one after the other
// and the second sees what the first did. FOR NO KEY UPDATE conflicts with itself but not with the
// foreign-key checks of ordinary inserts, so changes that need no check are never held up.
func lockWorkspace(ctx context.Context, tx pgx.Tx, workspaceID uuid.UUID) error {
	var locked int

	err := tx.QueryRow(ctx,
		`SELECT 1 FROM workspaces WHERE id = $1 AND deleted_at IS NULL FOR NO KEY UPDATE`,
		workspaceID,
	).Scan(&locked)
	if dbx.IsNoRows(err) {
		return notFound("The workspace does not exist.")
	}

	if err != nil {
		return fmt.Errorf("lock the workspace: %w", err)
	}

	return nil
}

// inWorkspaceTx runs fn in a transaction that holds the workspace lock, and commits when fn
// returns nil. The checks and the write of fn are one unit that no other change in the workspace
// can interleave with.
func (s *Service) inWorkspaceTx(ctx context.Context, workspaceID uuid.UUID, fn func(tx pgx.Tx) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin the transaction: %w", err)
	}

	// Rolling back after a commit is a no-op, so this only cleans up when an error returns early.
	defer func() { _ = tx.Rollback(ctx) }()

	err = lockWorkspace(ctx, tx, workspaceID)
	if err != nil {
		return err
	}

	err = fn(tx)
	if err != nil {
		return err
	}

	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("commit the transaction: %w", err)
	}

	return nil
}
