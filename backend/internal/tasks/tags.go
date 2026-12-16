package tasks

import (
	"context"
	"fmt"

	"github.com/chetansinghsajwan/odyssey/backend/internal/dbx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ListTags returns the workspace's tags in alphabetical order.
func (s *Service) ListTags(ctx context.Context, workspaceID uuid.UUID) ([]Tag, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, name FROM tags
		WHERE workspace_id = $1 AND deleted_at IS NULL
		ORDER BY lower(name)`,
		workspaceID,
	)
	if err != nil {
		return nil, fmt.Errorf("list the tags: %w", err)
	}
	defer rows.Close()

	tags := []Tag{}

	for rows.Next() {
		var tag Tag

		err = rows.Scan(&tag.ID, &tag.Name)
		if err != nil {
			return nil, fmt.Errorf("read a tag: %w", err)
		}

		tags = append(tags, tag)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("list the tags: %w", err)
	}

	return tags, nil
}

// CreateTag adds a tag to the workspace. Names are unique without regard to case.
func (s *Service) CreateTag(ctx context.Context, workspaceID uuid.UUID, name string) (Tag, error) {
	name, err := checkText(name, "tag name", maxNameLength)
	if err != nil {
		return Tag{}, err
	}

	tag := Tag{Name: name}

	err = s.pool.QueryRow(ctx,
		`INSERT INTO tags (workspace_id, name) VALUES ($1, $2) RETURNING id`,
		workspaceID, tag.Name,
	).Scan(&tag.ID)
	if dbx.IsUniqueViolation(err) {
		return Tag{}, conflict("A tag named %q already exists.", tag.Name)
	}

	if err != nil {
		return Tag{}, fmt.Errorf("insert the tag: %w", err)
	}

	return tag, nil
}

// DeleteTag removes a tag from the workspace and from every task, transaction and recurring rule
// that carries it.
func (s *Service) DeleteTag(ctx context.Context, workspaceID, tagID uuid.UUID) error {
	return s.inWorkspaceTx(ctx, workspaceID, func(tx pgx.Tx) error {
		result, err := tx.Exec(ctx,
			`UPDATE tags SET deleted_at = now()
			WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL`,
			tagID, workspaceID,
		)
		if err != nil {
			return fmt.Errorf("delete the tag: %w", err)
		}

		if result.RowsAffected() == 0 {
			return notFound("The tag does not exist.")
		}

		for _, statement := range []string{
			`UPDATE task_tags SET deleted_at = now() WHERE tag_id = $1 AND deleted_at IS NULL`,
			`UPDATE transaction_tags SET deleted_at = now() WHERE tag_id = $1 AND deleted_at IS NULL`,
			`UPDATE recurring_rule_tags SET deleted_at = now() WHERE tag_id = $1 AND deleted_at IS NULL`,
		} {
			_, err = tx.Exec(ctx, statement, tagID)
			if err != nil {
				return fmt.Errorf("remove the tag from what carries it: %w", err)
			}
		}

		return nil
	})
}
