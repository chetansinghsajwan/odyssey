package projects

import (
	"context"
	"fmt"

	"github.com/chetansinghsajwan/odyssey/backend/internal/dbx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// projectColumns are the columns of a project row, in the order scanProject reads them.
const projectColumns = `id, name, description, status, starts_on, ends_on, owner_id, color_index,
	created_at, updated_at, parent_id`

// scanProject reads one row of projectColumns.
func scanProject(row pgx.Row) (Project, error) {
	var project Project

	err := row.Scan(
		&project.ID, &project.Name, &project.Description, &project.Status, &project.StartsOn,
		&project.EndsOn, &project.OwnerID, &project.ColorIndex, &project.CreatedAt, &project.UpdatedAt,
		&project.ParentID,
	)

	return project, err
}

// List returns the workspace's projects, the active ones first and then by name. A status keeps
// only the projects with that status; empty keeps all.
func (s *Service) List(ctx context.Context, workspaceID uuid.UUID, status string) ([]Project, error) {
	var filter *string

	if status != "" {
		err := checkStatus(status)
		if err != nil {
			return nil, err
		}

		filter = &status
	}

	rows, err := s.pool.Query(ctx,
		`SELECT `+projectColumns+`
		FROM projects
		WHERE workspace_id = $1 AND deleted_at IS NULL AND ($2::text IS NULL OR status = $2)
		ORDER BY status <> 'active', lower(name), id`,
		workspaceID, filter,
	)
	if err != nil {
		return nil, fmt.Errorf("list the projects: %w", err)
	}
	defer rows.Close()

	projects := []Project{}

	for rows.Next() {
		project, err := scanProject(rows)
		if err != nil {
			return nil, fmt.Errorf("read a project: %w", err)
		}

		projects = append(projects, project)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("list the projects: %w", err)
	}

	return projects, nil
}

// lockProject locks the project's row against a change or a share lock until the transaction
// ends, and returns it. It returns a not-found error when the workspace has no such live project.
func lockProject(ctx context.Context, tx pgx.Tx, workspaceID, projectID uuid.UUID) (Project, error) {
	project, err := scanProject(tx.QueryRow(ctx,
		`SELECT `+projectColumns+`
		FROM projects
		WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL
		FOR UPDATE`,
		projectID, workspaceID,
	))
	if dbx.IsNoRows(err) {
		return Project{}, notFound("The project does not exist.")
	}

	if err != nil {
		return Project{}, fmt.Errorf("lock the project: %w", err)
	}

	return project, nil
}
