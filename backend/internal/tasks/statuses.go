package tasks

import (
	"context"
	"fmt"

	"github.com/chetansinghsajwan/odyssey/backend/internal/dbx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// statusCategories are the categories a status can have.
var statusCategories = map[string]bool{"to_do": true, "in_progress": true, "done": true}

// checkStatusInput validates a status and returns it with the name trimmed.
func checkStatusInput(in StatusInput) (StatusInput, error) {
	name, err := checkText(in.Name, "status name", maxNameLength)
	if err != nil {
		return in, err
	}

	in.Name = name

	if !statusCategories[in.Category] {
		return in, invalid("The category must be to_do, in_progress or done.")
	}

	return in, nil
}

// ListStatuses returns the workspace's statuses in board order.
func (s *Service) ListStatuses(ctx context.Context, workspaceID uuid.UUID) ([]Status, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, name, category::text, position
		FROM statuses
		WHERE workspace_id = $1 AND deleted_at IS NULL
		ORDER BY position, created_at`,
		workspaceID,
	)
	if err != nil {
		return nil, fmt.Errorf("list the statuses: %w", err)
	}
	defer rows.Close()

	statuses := []Status{}

	for rows.Next() {
		var status Status

		err = rows.Scan(&status.ID, &status.Name, &status.Category, &status.Position)
		if err != nil {
			return nil, fmt.Errorf("read a status: %w", err)
		}

		statuses = append(statuses, status)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("list the statuses: %w", err)
	}

	return statuses, nil
}

// CreateStatus adds a status to the workspace.
func (s *Service) CreateStatus(ctx context.Context, workspaceID uuid.UUID, in StatusInput) (Status, error) {
	in, err := checkStatusInput(in)
	if err != nil {
		return Status{}, err
	}

	status := Status{Name: in.Name, Category: in.Category, Position: in.Position}

	err = s.pool.QueryRow(ctx,
		`INSERT INTO statuses (workspace_id, name, category, position)
		VALUES ($1, $2, $3::status_category, $4) RETURNING id`,
		workspaceID, status.Name, status.Category, status.Position,
	).Scan(&status.ID)
	if dbx.IsUniqueViolation(err) {
		return Status{}, conflict("A status named %q already exists.", status.Name)
	}

	if err != nil {
		return Status{}, fmt.Errorf("insert the status: %w", err)
	}

	return status, nil
}

// UpdateStatus replaces a status's name, category and position.
func (s *Service) UpdateStatus(ctx context.Context, workspaceID, statusID uuid.UUID, in StatusInput) (Status, error) {
	in, err := checkStatusInput(in)
	if err != nil {
		return Status{}, err
	}

	status := Status{ID: statusID, Name: in.Name, Category: in.Category, Position: in.Position}

	err = s.inWorkspaceTx(ctx, workspaceID, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx,
			`UPDATE statuses SET name = $3, category = $4::status_category, position = $5
			WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL
			RETURNING id`,
			statusID, workspaceID, status.Name, status.Category, status.Position,
		).Scan(&status.ID)
		if dbx.IsNoRows(err) {
			return notFound("The status does not exist.")
		}

		if dbx.IsUniqueViolation(err) {
			return conflict("A status named %q already exists.", status.Name)
		}

		if err != nil {
			return fmt.Errorf("update the status: %w", err)
		}

		return nil
	})
	if err != nil {
		return Status{}, err
	}

	return status, nil
}

// DeleteStatus removes a status. A status that still has tasks cannot be removed, because those
// tasks would have no column. The check and the delete run in one transaction under the workspace
// lock, so a task cannot be created in the status in between.
func (s *Service) DeleteStatus(ctx context.Context, workspaceID, statusID uuid.UUID) error {
	return s.inWorkspaceTx(ctx, workspaceID, func(tx pgx.Tx) error {
		inUse, err := dbx.Exists(ctx, tx,
			`SELECT EXISTS (
				SELECT 1 FROM tasks WHERE status_id = $1 AND workspace_id = $2 AND deleted_at IS NULL
			)`,
			statusID, workspaceID,
		)
		if err != nil {
			return fmt.Errorf("check the status is unused: %w", err)
		}

		if inUse {
			return conflict("The status still has tasks. Move them to another status first.")
		}

		tag, err := tx.Exec(ctx,
			`UPDATE statuses SET deleted_at = now()
			WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL`,
			statusID, workspaceID,
		)
		if err != nil {
			return fmt.Errorf("delete the status: %w", err)
		}

		if tag.RowsAffected() == 0 {
			return notFound("The status does not exist.")
		}

		return nil
	})
}
