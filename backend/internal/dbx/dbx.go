// Package dbx holds the small database helpers that the task and finance services share.
package dbx

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// uniqueViolation is the Postgres error code for breaking a unique index.
const uniqueViolation = "23505"

// Querier is what a check needs from the database. A connection pool and a transaction both
// satisfy it, so a check run inside a transaction uses the transaction's connection and does not
// ask the pool for a second one.
type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Exists runs a query that returns one boolean, and returns it.
func Exists(ctx context.Context, q Querier, query string, args ...any) (bool, error) {
	var found bool

	err := q.QueryRow(ctx, query, args...).Scan(&found)
	if err != nil {
		return false, fmt.Errorf("check a row exists: %w", err)
	}

	return found, nil
}

// LockWorkspace locks the workspace's row inside the transaction until it ends, and reports
// whether the workspace exists. Every change that checks something and then writes on the
// strength of it takes this lock first, so two such changes in one workspace run one after the
// other and the second sees what the first did. FOR NO KEY UPDATE conflicts with itself but not
// with the foreign-key checks of ordinary inserts, so changes that need no check are never held up.
func LockWorkspace(ctx context.Context, tx pgx.Tx, workspaceID uuid.UUID) (bool, error) {
	var locked int

	err := tx.QueryRow(ctx,
		`SELECT 1 FROM workspaces WHERE id = $1 AND deleted_at IS NULL FOR NO KEY UPDATE`,
		workspaceID,
	).Scan(&locked)
	if IsNoRows(err) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("lock the workspace: %w", err)
	}

	return true, nil
}

// IsUniqueViolation reports whether an error is a unique-index violation.
func IsUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError

	return errors.As(err, &pgErr) && pgErr.Code == uniqueViolation
}

// IsNoRows reports whether a single-row query found nothing.
func IsNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}

// UUIDStrings returns the IDs as strings, which is how they are passed as a Postgres uuid array.
func UUIDStrings(ids []uuid.UUID) []string {
	texts := make([]string, len(ids))
	for i, id := range ids {
		texts[i] = id.String()
	}

	return texts
}

// UniqueIDs returns the IDs with duplicates removed, in their first-seen order.
func UniqueIDs(ids []uuid.UUID) []uuid.UUID {
	seen := make(map[uuid.UUID]bool, len(ids))
	unique := make([]uuid.UUID, 0, len(ids))

	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}

	return unique
}
