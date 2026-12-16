package tasks

import (
	"context"
	"fmt"

	"github.com/chetansinghsajwan/odyssey/backend/internal/dbx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// lockWorkspace locks the workspace's row inside the transaction until it ends. See
// dbx.LockWorkspace for what the lock is for.
func lockWorkspace(ctx context.Context, tx pgx.Tx, workspaceID uuid.UUID) error {
	found, err := dbx.LockWorkspace(ctx, tx, workspaceID)
	if err != nil {
		return err
	}

	if !found {
		return notFound("The workspace does not exist.")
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
