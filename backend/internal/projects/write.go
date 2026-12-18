package projects

import (
	"context"
	"fmt"
	"time"

	"github.com/chetansinghsajwan/odyssey/backend/internal/dbx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Create adds a project to the workspace. Names are unique without regard to case.
func (s *Service) Create(ctx context.Context, workspaceID uuid.UUID, in ProjectInput) (Project, error) {
	in, err := checkInput(in)
	if err != nil {
		return Project{}, err
	}

	var project Project

	err = s.inWorkspaceTx(ctx, workspaceID, func(tx pgx.Tx) error {
		err := checkOwner(ctx, tx, workspaceID, in.OwnerID)
		if err != nil {
			return err
		}

		err = checkParent(ctx, tx, workspaceID, nil, in.ParentID)
		if err != nil {
			return err
		}

		project, err = scanProject(tx.QueryRow(ctx,
			`INSERT INTO projects (workspace_id, name, description, status, starts_on, ends_on, owner_id,
				color_index, parent_id)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			RETURNING `+projectColumns,
			workspaceID, in.Name, in.Description, in.Status, in.StartsOn, in.EndsOn, in.OwnerID, in.ColorIndex,
			in.ParentID,
		))
		if dbx.IsUniqueViolation(err) {
			return conflict("A project named %q already exists.", in.Name)
		}

		if err != nil {
			return fmt.Errorf("insert the project: %w", err)
		}

		return nil
	})
	if err != nil {
		return Project{}, err
	}

	return project, nil
}

// Update replaces all of a project's fields. When the input carries ExpectedUpdatedAt and the
// stored project changed since, nothing is written and the error is a conflict.
func (s *Service) Update(ctx context.Context, workspaceID, projectID uuid.UUID, in ProjectInput) (Project, error) {
	in, err := checkInput(in)
	if err != nil {
		return Project{}, err
	}

	var project Project

	err = s.inWorkspaceTx(ctx, workspaceID, func(tx pgx.Tx) error {
		current, err := lockProject(ctx, tx, workspaceID, projectID)
		if err != nil {
			return err
		}

		// The times are compared to the microsecond, which is all Postgres keeps.
		if in.ExpectedUpdatedAt != nil &&
			!current.UpdatedAt.Truncate(time.Microsecond).Equal(in.ExpectedUpdatedAt.Truncate(time.Microsecond)) {
			return conflict("The project was changed by someone else. Reload it and try again.")
		}

		err = checkOwner(ctx, tx, workspaceID, in.OwnerID)
		if err != nil {
			return err
		}

		err = checkParent(ctx, tx, workspaceID, &projectID, in.ParentID)
		if err != nil {
			return err
		}

		project, err = scanProject(tx.QueryRow(ctx,
			`UPDATE projects SET name = $3, description = $4, status = $5, starts_on = $6, ends_on = $7,
				owner_id = $8, color_index = $9, parent_id = $10
			WHERE id = $1 AND workspace_id = $2
			RETURNING `+projectColumns,
			projectID, workspaceID, in.Name, in.Description, in.Status, in.StartsOn, in.EndsOn, in.OwnerID,
			in.ColorIndex, in.ParentID,
		))
		if dbx.IsUniqueViolation(err) {
			return conflict("A project named %q already exists.", in.Name)
		}

		if err != nil {
			return fmt.Errorf("update the project: %w", err)
		}

		return nil
	})
	if err != nil {
		return Project{}, err
	}

	return project, nil
}

// Delete removes a project. Its tasks, transactions and time entries stay and lose the project, in
// the same database transaction. The project row is locked first, so a row that is being linked
// to it either commits before the delete, and is unlinked by it, or finds the project gone.
func (s *Service) Delete(ctx context.Context, workspaceID, projectID uuid.UUID) error {
	return s.inWorkspaceTx(ctx, workspaceID, func(tx pgx.Tx) error {
		deleted, err := lockProject(ctx, tx, workspaceID, projectID)
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, `UPDATE projects SET deleted_at = now() WHERE id = $1`, projectID)
		if err != nil {
			return fmt.Errorf("delete the project: %w", err)
		}

		// The sub-projects move up to the deleted project's parent, or become top-level.
		_, err = tx.Exec(ctx,
			`UPDATE projects SET parent_id = $2 WHERE parent_id = $1 AND deleted_at IS NULL`,
			projectID, deleted.ParentID,
		)
		if err != nil {
			return fmt.Errorf("move the sub-projects up: %w", err)
		}

		for _, statement := range []string{
			`UPDATE tasks SET project_id = NULL WHERE project_id = $1 AND deleted_at IS NULL`,
			`UPDATE transactions SET project_id = NULL WHERE project_id = $1 AND deleted_at IS NULL`,
			`UPDATE time_entries SET project_id = NULL WHERE project_id = $1 AND deleted_at IS NULL`,
		} {
			_, err = tx.Exec(ctx, statement, projectID)
			if err != nil {
				return fmt.Errorf("remove the project from what uses it: %w", err)
			}
		}

		return nil
	})
}
