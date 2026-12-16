package tasks

import (
	"context"
	"fmt"

	"github.com/chetansinghsajwan/odyssey/backend/internal/dbx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// dependencyTypes are the values a dependency's type can have.
var dependencyTypes = map[string]bool{
	"finish_to_start":  true,
	"start_to_start":   true,
	"finish_to_finish": true,
	"start_to_finish":  true,
}

// ListDependencies returns every dependency between the workspace's tasks.
func (s *Service) ListDependencies(ctx context.Context, workspaceID uuid.UUID) ([]Dependency, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, predecessor_id, successor_id, type::text, lag_hours::float8
		FROM task_dependencies
		WHERE workspace_id = $1 AND deleted_at IS NULL
		ORDER BY created_at, id`,
		workspaceID,
	)
	if err != nil {
		return nil, fmt.Errorf("list the dependencies: %w", err)
	}
	defer rows.Close()

	dependencies := []Dependency{}

	for rows.Next() {
		var dependency Dependency

		err = rows.Scan(&dependency.ID, &dependency.PredecessorID, &dependency.SuccessorID,
			&dependency.Type, &dependency.LagHours)
		if err != nil {
			return nil, fmt.Errorf("read a dependency: %w", err)
		}

		dependencies = append(dependencies, dependency)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("list the dependencies: %w", err)
	}

	return dependencies, nil
}

// CreateDependency makes one task wait for another. Both tasks must be in the workspace, and the
// dependency must not close a loop, because tasks that wait for each other can never start. The
// checks and the insert run in one transaction under the workspace lock, so two dependencies
// that would close a loop together cannot both be added.
func (s *Service) CreateDependency(ctx context.Context, workspaceID uuid.UUID, in DependencyInput) (Dependency, error) {
	if in.Type == "" {
		in.Type = "finish_to_start"
	}

	if !dependencyTypes[in.Type] {
		return Dependency{}, invalid("The type must be finish_to_start, start_to_start, finish_to_finish or start_to_finish.")
	}

	if in.PredecessorID == in.SuccessorID {
		return Dependency{}, invalid("A task cannot depend on itself.")
	}

	err := checkHours(in.LagHours, -maxHours, "lag")
	if err != nil {
		return Dependency{}, err
	}

	dependency := Dependency{
		PredecessorID: in.PredecessorID,
		SuccessorID:   in.SuccessorID,
		Type:          in.Type,
		LagHours:      in.LagHours,
	}

	err = s.inWorkspaceTx(ctx, workspaceID, func(tx pgx.Tx) error {
		for _, taskID := range []uuid.UUID{in.PredecessorID, in.SuccessorID} {
			found, err := taskExists(ctx, tx, workspaceID, taskID)
			if err != nil {
				return err
			}

			if !found {
				return invalid("Both tasks must exist in this workspace.")
			}
		}

		// A loop appears when the predecessor already waits, directly or not, for the successor.
		loops, err := dbx.Exists(ctx, tx,
			`WITH RECURSIVE waiting AS (
				SELECT successor_id AS id FROM task_dependencies
				WHERE predecessor_id = $1 AND deleted_at IS NULL
				UNION
				SELECT d.successor_id FROM task_dependencies AS d
				INNER JOIN waiting AS w ON d.predecessor_id = w.id
				WHERE d.deleted_at IS NULL
			)
			SELECT EXISTS (SELECT 1 FROM waiting WHERE id = $2)`,
			in.SuccessorID, in.PredecessorID,
		)
		if err != nil {
			return err
		}

		if loops {
			return invalid("That dependency would make the tasks wait for each other in a loop.")
		}

		err = tx.QueryRow(ctx,
			`INSERT INTO task_dependencies (workspace_id, predecessor_id, successor_id, type, lag_hours)
			VALUES ($1, $2, $3, $4::dependency_type, $5)
			RETURNING id`,
			workspaceID, dependency.PredecessorID, dependency.SuccessorID, dependency.Type, dependency.LagHours,
		).Scan(&dependency.ID)
		if dbx.IsUniqueViolation(err) {
			return conflict("That dependency already exists.")
		}

		if err != nil {
			return fmt.Errorf("insert the dependency: %w", err)
		}

		return nil
	})
	if err != nil {
		return Dependency{}, err
	}

	return dependency, nil
}

// DeleteDependency removes a dependency.
func (s *Service) DeleteDependency(ctx context.Context, workspaceID, dependencyID uuid.UUID) error {
	result, err := s.pool.Exec(ctx,
		`UPDATE task_dependencies SET deleted_at = now()
		WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL`,
		dependencyID, workspaceID,
	)
	if err != nil {
		return fmt.Errorf("delete the dependency: %w", err)
	}

	if result.RowsAffected() == 0 {
		return notFound("The dependency does not exist.")
	}

	return nil
}
