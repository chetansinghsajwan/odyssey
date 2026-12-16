package projects

import (
	"context"
	"fmt"

	"github.com/chetansinghsajwan/odyssey/backend/internal/dbx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// inWorkspaceTx runs fn in a transaction that holds the workspace lock, and commits when fn
// returns nil. A project change takes the same lock as a task change, so it never interleaves
// with one.
func (s *Service) inWorkspaceTx(ctx context.Context, workspaceID uuid.UUID, fn func(tx pgx.Tx) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin the transaction: %w", err)
	}

	// Rolling back after a commit is a no-op, so this only cleans up when an error returns early.
	defer func() { _ = tx.Rollback(ctx) }()

	found, err := dbx.LockWorkspace(ctx, tx, workspaceID)
	if err != nil {
		return err
	}

	if !found {
		return notFound("The workspace does not exist.")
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
