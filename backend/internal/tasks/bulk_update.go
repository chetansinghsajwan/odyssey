package tasks

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// BulkTaskChanges are the fields a bulk update sets on every task it names. A field that is left
// out keeps each task's own value.
type BulkTaskChanges struct {
	// StatusID moves the tasks to this board column.
	StatusID *uuid.UUID

	// Priority is none, low, medium, high or urgent. Empty leaves it.
	Priority string

	// AssigneeID gives the tasks to this user. It cannot be combined with ClearAssignee.
	AssigneeID *uuid.UUID

	// ClearAssignee removes the assignee. It cannot be combined with AssigneeID.
	ClearAssignee bool

	// StartsAt is the new start. Each task keeps its duration, so its end moves with it.
	StartsAt *time.Time

	// AddTagIDs are tags to put on the tasks, next to the ones they have.
	AddTagIDs []uuid.UUID

	// RemoveTagIDs are tags to take off the tasks.
	RemoveTagIDs []uuid.UUID
}

// checkBulkTaskChanges checks the changes against the rules that need no database: something must
// change, the assignee cannot be both set and cleared, the priority must be known, and a tag
// cannot be both added and removed.
func checkBulkTaskChanges(changes BulkTaskChanges) error {
	nothing := changes.StatusID == nil && changes.Priority == "" && changes.AssigneeID == nil &&
		!changes.ClearAssignee && changes.StartsAt == nil &&
		len(changes.AddTagIDs) == 0 && len(changes.RemoveTagIDs) == 0
	if nothing {
		return invalid("Set at least one field to change.")
	}

	if changes.AssigneeID != nil && changes.ClearAssignee {
		return invalid("Set the assignee or clear it, not both.")
	}

	if changes.Priority != "" && !priorities[changes.Priority] {
		return invalid("The priority must be none, low, medium, high or urgent.")
	}

	adding := make(map[uuid.UUID]bool, len(changes.AddTagIDs))
	for _, id := range changes.AddTagIDs {
		adding[id] = true
	}

	for _, id := range changes.RemoveTagIDs {
		if adding[id] {
			return invalid("The tag %s is both added and removed.", id)
		}
	}

	return nil
}

// checkBulkTaskReferences checks, once for the whole batch, that the status, assignee and tags the
// changes name belong to the workspace.
func (s *Service) checkBulkTaskReferences(ctx context.Context, workspaceID uuid.UUID, changes BulkTaskChanges) error {
	if changes.StatusID != nil {
		found, err := s.exists(ctx,
			`SELECT EXISTS (
				SELECT 1 FROM statuses WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL
			)`,
			*changes.StatusID, workspaceID,
		)
		if err != nil {
			return err
		}

		if !found {
			return invalid("The status does not exist in this workspace.")
		}
	}

	err := s.checkAssignee(ctx, workspaceID, changes.AssigneeID)
	if err != nil {
		return err
	}

	return s.checkTags(ctx, workspaceID, append(append([]uuid.UUID{}, changes.AddTagIDs...), changes.RemoveTagIDs...))
}

// BulkUpdateTasks applies the changes to many tasks in one database transaction and returns the
// changed tasks in the order of the IDs. Each task is checked and written as UpdateTask would
// check and write it with the changes laid over its current fields. It is all or nothing: when
// any ID is not a task of the workspace, or any task would break a rule, nothing changes, and the
// error names the task.
func (s *Service) BulkUpdateTasks(ctx context.Context, workspaceID uuid.UUID, ids []uuid.UUID, changes BulkTaskChanges) ([]Task, error) {
	err := checkBulkIDs(ids)
	if err != nil {
		return nil, err
	}

	err = checkBulkTaskChanges(changes)
	if err != nil {
		return nil, err
	}

	err = s.checkBulkTaskReferences(ctx, workspaceID, changes)
	if err != nil {
		return nil, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin the bulk task update: %w", err)
	}

	// Rolling back after a commit is a no-op, so this only cleans up when an error returns early.
	defer func() { _ = tx.Rollback(ctx) }()

	err = lockTasks(ctx, tx, workspaceID, ids)
	if err != nil {
		return nil, err
	}

	// A task's end only needs working out again when its start or its assignee, whose calendar
	// sets the working hours, changes.
	reschedule := changes.StartsAt != nil || changes.AssigneeID != nil || changes.ClearAssignee

	for _, id := range ids {
		current, err := scanTask(tx.QueryRow(ctx, taskQuery, workspaceID, id))
		if err != nil {
			return nil, fmt.Errorf("read the task %s: %w", id, err)
		}

		in, err := s.checkTaskInput(ctx, workspaceID, &id, bulkTaskInput(current, changes))
		if err == nil && reschedule {
			err = s.applySchedule(ctx, workspaceID, &in)
		}

		if err == nil {
			err = updateTaskRow(ctx, tx, workspaceID, id, in)
		}

		if err != nil {
			return nil, nameTask(err, current)
		}
	}

	updated := make([]Task, 0, len(ids))

	for _, id := range ids {
		task, err := scanTask(tx.QueryRow(ctx, taskQuery, workspaceID, id))
		if err != nil {
			return nil, fmt.Errorf("read the updated task %s: %w", id, err)
		}

		updated = append(updated, task)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return nil, fmt.Errorf("commit the bulk task update: %w", err)
	}

	return updated, nil
}

// bulkTaskInput lays the changes over a task's current fields, giving the full input an update
// takes.
func bulkTaskInput(task Task, changes BulkTaskChanges) TaskInput {
	in := TaskInput{
		ParentID:      task.ParentID,
		Title:         task.Title,
		Description:   task.Description,
		AssigneeID:    task.AssigneeID,
		StatusID:      task.StatusID,
		Priority:      task.Priority,
		StartsAt:      task.StartsAt,
		EndsAt:        task.EndsAt,
		DurationHours: task.DurationHours,
		IsEndPinned:   task.IsEndPinned,
		TagIDs:        changeTags(task.TagIDs, changes.AddTagIDs, changes.RemoveTagIDs),
	}

	if changes.StatusID != nil {
		in.StatusID = *changes.StatusID
	}

	if changes.Priority != "" {
		in.Priority = changes.Priority
	}

	if changes.AssigneeID != nil {
		in.AssigneeID = changes.AssigneeID
	}

	if changes.ClearAssignee {
		in.AssigneeID = nil
	}

	if changes.StartsAt != nil {
		moveStart(&in, task, *changes.StartsAt)
	}

	return in
}

// moveStart gives the input a new start and moves the end with it. A task whose end follows from
// its duration gets its end worked out again from the new start, so its end is cleared here. A
// task with a pinned end, or one with no duration, keeps its length by moving the end by the
// same amount as the start.
func moveStart(in *TaskInput, task Task, start time.Time) {
	in.StartsAt = &start

	if !task.IsEndPinned && task.DurationHours != nil {
		in.EndsAt = nil

		return
	}

	if task.StartsAt == nil || task.EndsAt == nil {
		return
	}

	end := task.EndsAt.Add(start.Sub(*task.StartsAt))
	in.EndsAt = &end
}

// changeTags returns the tags a task has after the change: its current ones plus those to add,
// minus those to remove.
func changeTags(current, add, remove []uuid.UUID) []uuid.UUID {
	removed := make(map[uuid.UUID]bool, len(remove))
	for _, id := range remove {
		removed[id] = true
	}

	result := make([]uuid.UUID, 0, len(current)+len(add))

	for _, id := range uniqueIDs(append(append([]uuid.UUID{}, current...), add...)) {
		if !removed[id] {
			result = append(result, id)
		}
	}

	return result
}

// nameTask puts the task's title in front of the message of an error the user can fix, so a bulk
// request says which task broke a rule. Other errors are returned with the task's ID added.
func nameTask(err error, task Task) error {
	var userError *Error
	if errors.As(err, &userError) {
		return &Error{Kind: userError.Kind, Message: fmt.Sprintf("The task %q: %s", task.Title, userError.Message)}
	}

	return fmt.Errorf("change the task %s: %w", task.ID, err)
}
