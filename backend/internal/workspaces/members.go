package workspaces

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store reads workspaces and their members from the database.
type Store struct {
	// pool is the database connection pool.
	pool *pgxpool.Pool
}

// NewStore returns a Store that uses the pool.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// IsMember reports whether a user belongs to a workspace.
func (s *Store) IsMember(ctx context.Context, workspaceID, userID uuid.UUID) (bool, error) {
	var isMember bool

	err := s.pool.QueryRow(ctx,
		`SELECT EXISTS (
			SELECT 1
			FROM workspace_members AS m
			INNER JOIN workspaces AS w ON w.id = m.workspace_id
			WHERE m.workspace_id = $1 AND m.user_id = $2
				AND m.deleted_at IS NULL AND w.deleted_at IS NULL
		)`,
		workspaceID, userID,
	).Scan(&isMember)
	if err != nil {
		return false, fmt.Errorf("check the workspace membership: %w", err)
	}

	return isMember, nil
}

// ListForUser returns the workspaces a user belongs to, the personal one first.
func (s *Store) ListForUser(ctx context.Context, userID uuid.UUID) ([]Workspace, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT w.id, w.name, w.is_personal, w.time_zone, w.currency_code
		FROM workspaces AS w
		INNER JOIN workspace_members AS m ON m.workspace_id = w.id
		WHERE m.user_id = $1 AND m.deleted_at IS NULL AND w.deleted_at IS NULL
		ORDER BY w.is_personal DESC, w.created_at`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list the workspaces: %w", err)
	}
	defer rows.Close()

	workspaces := []Workspace{}

	for rows.Next() {
		var workspace Workspace

		err = rows.Scan(&workspace.ID, &workspace.Name, &workspace.IsPersonal, &workspace.TimeZone, &workspace.CurrencyCode)
		if err != nil {
			return nil, fmt.Errorf("read a workspace: %w", err)
		}

		workspaces = append(workspaces, workspace)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("list the workspaces: %w", err)
	}

	return workspaces, nil
}

// UpdateSettings changes the workspace's settings and returns the workspace. A nil field stays as
// it is. The currency changes the default for new accounts and budgets only: nothing that exists
// is touched. The caller has checked the code with ValidateCurrencyCode.
func (s *Store) UpdateSettings(ctx context.Context, workspaceID uuid.UUID, currencyCode *string) (Workspace, error) {
	var workspace Workspace

	err := s.pool.QueryRow(ctx,
		`UPDATE workspaces SET currency_code = COALESCE($2, currency_code)
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING id, name, is_personal, time_zone, currency_code`,
		workspaceID, currencyCode,
	).Scan(&workspace.ID, &workspace.Name, &workspace.IsPersonal, &workspace.TimeZone, &workspace.CurrencyCode)
	if err != nil {
		return Workspace{}, fmt.Errorf("update the workspace: %w", err)
	}

	return workspace, nil
}
