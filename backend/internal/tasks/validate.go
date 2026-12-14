package tasks

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// priorities are the values a task's priority can have.
var priorities = map[string]bool{"none": true, "low": true, "medium": true, "high": true, "urgent": true}

// exists runs a query that returns one boolean, and returns it.
func (s *Service) exists(ctx context.Context, query string, args ...any) (bool, error) {
	var found bool

	err := s.pool.QueryRow(ctx, query, args...).Scan(&found)
	if err != nil {
		return false, fmt.Errorf("check a row exists: %w", err)
	}

	return found, nil
}

// checkTaskInput checks a task against the rules that need the database: the status, parent,
// assignee and tags must belong to the workspace, and the parent must not be the task or one of
// its own subtasks. It returns the input with the title trimmed and the priority filled in.
// taskID is nil when the task is being created.
func (s *Service) checkTaskInput(ctx context.Context, workspaceID uuid.UUID, taskID *uuid.UUID, in TaskInput) (TaskInput, error) {
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" {
		return in, invalid("The task needs a title.")
	}

	if in.Priority == "" {
		in.Priority = "none"
	}

	if !priorities[in.Priority] {
		return in, invalid("The priority must be none, low, medium, high or urgent.")
	}

	statusExists, err := s.exists(ctx,
		`SELECT EXISTS (
			SELECT 1 FROM statuses WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL
		)`,
		in.StatusID, workspaceID,
	)
	if err != nil {
		return in, err
	}

	if !statusExists {
		return in, invalid("The status does not exist in this workspace.")
	}

	err = s.checkParent(ctx, workspaceID, taskID, in.ParentID)
	if err != nil {
		return in, err
	}

	err = s.checkAssignee(ctx, workspaceID, in.AssigneeID)
	if err != nil {
		return in, err
	}

	return in, s.checkTags(ctx, workspaceID, in.TagIDs)
}

// checkParent checks that the parent is a task of the workspace and does not make a loop.
func (s *Service) checkParent(ctx context.Context, workspaceID uuid.UUID, taskID, parentID *uuid.UUID) error {
	if parentID == nil {
		return nil
	}

	parentExists, err := s.exists(ctx,
		`SELECT EXISTS (
			SELECT 1 FROM tasks WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL
		)`,
		*parentID, workspaceID,
	)
	if err != nil {
		return err
	}

	if !parentExists {
		return invalid("The parent task does not exist in this workspace.")
	}

	if taskID == nil {
		return nil
	}

	// The new parent must not be the task itself or anything below it, or the tree would loop.
	loops, err := s.exists(ctx,
		`WITH RECURSIVE subtree AS (
			SELECT id FROM tasks WHERE id = $1 AND deleted_at IS NULL
			UNION
			SELECT t.id FROM tasks AS t
			INNER JOIN subtree AS s ON t.parent_id = s.id
			WHERE t.deleted_at IS NULL
		)
		SELECT EXISTS (SELECT 1 FROM subtree WHERE id = $2)`,
		*taskID, *parentID,
	)
	if err != nil {
		return err
	}

	if loops {
		return invalid("A task cannot be a subtask of itself or of one of its own subtasks.")
	}

	return nil
}

// checkAssignee checks that the assignee is a member of the workspace.
func (s *Service) checkAssignee(ctx context.Context, workspaceID uuid.UUID, assigneeID *uuid.UUID) error {
	if assigneeID == nil {
		return nil
	}

	isMember, err := s.exists(ctx,
		`SELECT EXISTS (
			SELECT 1 FROM workspace_members
			WHERE workspace_id = $1 AND user_id = $2 AND deleted_at IS NULL
		)`,
		workspaceID, *assigneeID,
	)
	if err != nil {
		return err
	}

	if !isMember {
		return invalid("The assignee is not a member of this workspace.")
	}

	return nil
}

// checkTags checks that every tag exists in the workspace.
func (s *Service) checkTags(ctx context.Context, workspaceID uuid.UUID, tagIDs []uuid.UUID) error {
	if len(tagIDs) == 0 {
		return nil
	}

	var found int

	err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM tags
		WHERE workspace_id = $1 AND deleted_at IS NULL AND id = ANY($2::uuid[])`,
		workspaceID, uuidStrings(tagIDs),
	).Scan(&found)
	if err != nil {
		return fmt.Errorf("check the tags: %w", err)
	}

	if found != len(uniqueIDs(tagIDs)) {
		return invalid("A tag does not exist in this workspace.")
	}

	return nil
}

// uuidStrings returns the IDs as strings, which is how they are passed as a Postgres uuid array.
func uuidStrings(ids []uuid.UUID) []string {
	texts := make([]string, len(ids))
	for i, id := range ids {
		texts[i] = id.String()
	}

	return texts
}

// uniqueIDs returns the IDs with duplicates removed, in their first-seen order.
func uniqueIDs(ids []uuid.UUID) []uuid.UUID {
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
