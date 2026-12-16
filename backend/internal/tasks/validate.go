package tasks

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/chetansinghsajwan/odyssey/backend/internal/dbx"

	"github.com/google/uuid"
)

// priorities are the values a task's priority can have.
var priorities = map[string]bool{"none": true, "low": true, "medium": true, "high": true, "urgent": true}

// The size limits of the text and numbers a client sends. The API schema has the same limits. The
// hour limits are what the NUMERIC(8, 2) columns hold.
const (
	// maxTitleLength is the most characters a task title has.
	maxTitleLength = 300

	// maxDescriptionLength is the most characters a task description has.
	maxDescriptionLength = 20000

	// maxNameLength is the most characters a status or tag name has.
	maxNameLength = 100

	// maxTaskTags is the most tags one task carries.
	maxTaskTags = 50

	// maxHours is the largest absolute value of a duration or a lag, in hours.
	maxHours = 999999.99
)

// checkText trims a name or title and checks it is not empty and not longer than max characters.
// what is the noun for the messages, such as "task title".
func checkText(text, what string, limit int) (string, error) {
	text = strings.TrimSpace(text)

	if text == "" {
		return "", invalid("The %s must not be empty.", what)
	}

	if utf8.RuneCountInString(text) > limit {
		return "", invalid("The %s must be at most %d characters.", what, limit)
	}

	return text, nil
}

// checkHours checks that a number of hours is a number between min and max, which also turns NaN
// and infinity away. what is the noun for the message.
func checkHours(hours, min float64, what string) error {
	if !(hours >= min && hours <= maxHours) {
		return invalid("The %s must be between %.2f and %.2f hours.", what, min, maxHours)
	}

	return nil
}

// statusExists reports whether the status is one of the workspace's.
func statusExists(ctx context.Context, q dbx.Querier, workspaceID, statusID uuid.UUID) (bool, error) {
	return dbx.Exists(ctx, q,
		`SELECT EXISTS (
			SELECT 1 FROM statuses WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL
		)`,
		statusID, workspaceID,
	)
}

// taskExists reports whether the task is one of the workspace's.
func taskExists(ctx context.Context, q dbx.Querier, workspaceID, taskID uuid.UUID) (bool, error) {
	return dbx.Exists(ctx, q,
		`SELECT EXISTS (
			SELECT 1 FROM tasks WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL
		)`,
		taskID, workspaceID,
	)
}

// checkTaskFields checks the parts of a task input that need no database: the title, description,
// priority, duration and number of tags. It returns the input with the title trimmed and the
// priority filled in.
func checkTaskFields(in TaskInput) (TaskInput, error) {
	title, err := checkText(in.Title, "task title", maxTitleLength)
	if err != nil {
		return in, err
	}

	in.Title = title

	if utf8.RuneCountInString(in.Description) > maxDescriptionLength {
		return in, invalid("The description must be at most %d characters.", maxDescriptionLength)
	}

	if len(in.TagIDs) > maxTaskTags {
		return in, invalid("A task has at most %d tags.", maxTaskTags)
	}

	if in.Priority == "" {
		in.Priority = "none"
	}

	if !priorities[in.Priority] {
		return in, invalid("The priority must be none, low, medium, high or urgent.")
	}

	if in.DurationHours != nil {
		err = checkHours(*in.DurationHours, 0, "duration")
		if err != nil {
			return in, err
		}
	}

	return in, nil
}

// checkTaskInput checks a task against the rules that need the database: the status, parent,
// assignee, project and tags must belong to the workspace, and the parent must not be the task or one of
// its own subtasks. It returns the input with the title trimmed and the priority filled in.
// taskID is nil when the task is being created. Run it in the transaction that writes the task,
// holding the workspace lock, so what it saw is still true at the write.
func checkTaskInput(ctx context.Context, q dbx.Querier, workspaceID uuid.UUID, taskID *uuid.UUID, in TaskInput) (TaskInput, error) {
	in, err := checkTaskFields(in)
	if err != nil {
		return in, err
	}

	found, err := statusExists(ctx, q, workspaceID, in.StatusID)
	if err != nil {
		return in, err
	}

	if !found {
		return in, invalid("The status does not exist in this workspace.")
	}

	err = checkParent(ctx, q, workspaceID, taskID, in.ParentID)
	if err != nil {
		return in, err
	}

	err = checkAssignee(ctx, q, workspaceID, in.AssigneeID)
	if err != nil {
		return in, err
	}

	err = checkProject(ctx, q, workspaceID, in.ProjectID)
	if err != nil {
		return in, err
	}

	return in, checkTags(ctx, q, workspaceID, in.TagIDs)
}

// checkParent checks that the parent is a task of the workspace and does not make a loop.
func checkParent(ctx context.Context, q dbx.Querier, workspaceID uuid.UUID, taskID, parentID *uuid.UUID) error {
	if parentID == nil {
		return nil
	}

	found, err := taskExists(ctx, q, workspaceID, *parentID)
	if err != nil {
		return err
	}

	if !found {
		return invalid("The parent task does not exist in this workspace.")
	}

	if taskID == nil {
		return nil
	}

	// The new parent must not be the task itself or anything below it, or the tree would loop.
	loops, err := dbx.Exists(ctx, q,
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
func checkAssignee(ctx context.Context, q dbx.Querier, workspaceID uuid.UUID, assigneeID *uuid.UUID) error {
	if assigneeID == nil {
		return nil
	}

	isMember, err := dbx.Exists(ctx, q,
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

// checkProject checks that the project is a live project of the workspace. An archived project
// passes. It also takes a share lock on the project's row until the transaction ends, so the
// project cannot be deleted before the task that names it is written.
func checkProject(ctx context.Context, q dbx.Querier, workspaceID uuid.UUID, projectID *uuid.UUID) error {
	if projectID == nil {
		return nil
	}

	var locked uuid.UUID

	err := q.QueryRow(ctx,
		`SELECT id FROM projects WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL FOR SHARE`,
		*projectID, workspaceID,
	).Scan(&locked)
	if dbx.IsNoRows(err) {
		return invalid("The project does not exist in this workspace.")
	}

	if err != nil {
		return fmt.Errorf("check the project: %w", err)
	}

	return nil
}

// checkTags checks that every tag exists in the workspace.
func checkTags(ctx context.Context, q dbx.Querier, workspaceID uuid.UUID, tagIDs []uuid.UUID) error {
	if len(tagIDs) == 0 {
		return nil
	}

	var found int

	err := q.QueryRow(ctx,
		`SELECT count(*) FROM tags
		WHERE workspace_id = $1 AND deleted_at IS NULL AND id = ANY($2::uuid[])`,
		workspaceID, dbx.UUIDStrings(tagIDs),
	).Scan(&found)
	if err != nil {
		return fmt.Errorf("check the tags: %w", err)
	}

	if found != len(dbx.UniqueIDs(tagIDs)) {
		return invalid("A tag does not exist in this workspace.")
	}

	return nil
}
