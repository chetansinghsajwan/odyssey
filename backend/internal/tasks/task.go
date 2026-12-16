package tasks

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// taskQuery selects tasks of a workspace with the IDs of their tags. It takes the workspace ID
// and an optional task ID, which narrows the result to that task.
const taskQuery = `
SELECT t.id, t.parent_id, t.title, t.description, t.assignee_id, t.status_id, t.priority::text,
	t.starts_at, t.ends_at, t.duration_hours::float8, t.is_end_pinned, t.created_at, t.updated_at,
	COALESCE(array_agg(tt.tag_id::text) FILTER (WHERE tt.tag_id IS NOT NULL), '{}')
FROM tasks AS t
LEFT JOIN task_tags AS tt ON tt.task_id = t.id AND tt.deleted_at IS NULL
WHERE t.workspace_id = $1 AND t.deleted_at IS NULL AND ($2::uuid IS NULL OR t.id = $2)
GROUP BY t.id
ORDER BY t.created_at, t.id`

// scanTask reads one row of taskQuery.
func scanTask(row pgx.Row) (Task, error) {
	var (
		task    Task
		tagText []string
	)

	err := row.Scan(
		&task.ID, &task.ParentID, &task.Title, &task.Description, &task.AssigneeID, &task.StatusID,
		&task.Priority, &task.StartsAt, &task.EndsAt, &task.DurationHours, &task.IsEndPinned,
		&task.CreatedAt, &task.UpdatedAt, &tagText,
	)
	if err != nil {
		return Task{}, err
	}

	task.TagIDs = make([]uuid.UUID, 0, len(tagText))

	for _, text := range tagText {
		id, err := uuid.Parse(text)
		if err != nil {
			return Task{}, fmt.Errorf("read the tag ID %q of task %s: %w", text, task.ID, err)
		}

		task.TagIDs = append(task.TagIDs, id)
	}

	return task, nil
}

// ListTasks returns every task of the workspace, oldest first.
func (s *Service) ListTasks(ctx context.Context, workspaceID uuid.UUID) ([]Task, error) {
	rows, err := s.pool.Query(ctx, taskQuery, workspaceID, nil)
	if err != nil {
		return nil, fmt.Errorf("list the tasks: %w", err)
	}
	defer rows.Close()

	tasks := []Task{}

	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, fmt.Errorf("read a task: %w", err)
		}

		tasks = append(tasks, task)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("list the tasks: %w", err)
	}

	return tasks, nil
}

// GetTask returns one task of the workspace.
func (s *Service) GetTask(ctx context.Context, workspaceID, taskID uuid.UUID) (Task, error) {
	task, err := scanTask(s.pool.QueryRow(ctx, taskQuery, workspaceID, taskID))
	if pgNoRows(err) {
		return Task{}, notFound("The task does not exist.")
	}

	if err != nil {
		return Task{}, fmt.Errorf("get the task: %w", err)
	}

	return task, nil
}

// CreateTask adds a task to the workspace and works out the part of its schedule that follows
// from the rest.
func (s *Service) CreateTask(ctx context.Context, workspaceID uuid.UUID, in TaskInput) (Task, error) {
	in, err := s.checkTaskInput(ctx, workspaceID, nil, in)
	if err != nil {
		return Task{}, err
	}

	err = s.applySchedule(ctx, workspaceID, &in)
	if err != nil {
		return Task{}, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Task{}, fmt.Errorf("begin the task insert: %w", err)
	}

	// Rolling back after a commit is a no-op, so this only cleans up when an error returns early.
	defer func() { _ = tx.Rollback(ctx) }()

	var taskID uuid.UUID

	err = tx.QueryRow(ctx,
		`INSERT INTO tasks (workspace_id, parent_id, title, description, assignee_id, status_id,
			priority, starts_at, ends_at, duration_hours, is_end_pinned)
		VALUES ($1, $2, $3, $4, $5, $6, $7::task_priority, $8, $9, $10, $11)
		RETURNING id`,
		workspaceID, in.ParentID, in.Title, in.Description, in.AssigneeID, in.StatusID,
		in.Priority, in.StartsAt, in.EndsAt, in.DurationHours, in.IsEndPinned,
	).Scan(&taskID)
	if err != nil {
		return Task{}, fmt.Errorf("insert the task: %w", err)
	}

	err = setTaskTags(ctx, tx, taskID, in.TagIDs)
	if err != nil {
		return Task{}, err
	}

	err = tx.Commit(ctx)
	if err != nil {
		return Task{}, fmt.Errorf("commit the task insert: %w", err)
	}

	return s.GetTask(ctx, workspaceID, taskID)
}

// UpdateTask replaces all of a task's fields and works out the part of its schedule that follows
// from the rest.
func (s *Service) UpdateTask(ctx context.Context, workspaceID, taskID uuid.UUID, in TaskInput) (Task, error) {
	in, err := s.checkTaskInput(ctx, workspaceID, &taskID, in)
	if err != nil {
		return Task{}, err
	}

	err = s.applySchedule(ctx, workspaceID, &in)
	if err != nil {
		return Task{}, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Task{}, fmt.Errorf("begin the task update: %w", err)
	}

	// Rolling back after a commit is a no-op, so this only cleans up when an error returns early.
	defer func() { _ = tx.Rollback(ctx) }()

	err = updateTaskRow(ctx, tx, workspaceID, taskID, in)
	if err != nil {
		return Task{}, err
	}

	err = tx.Commit(ctx)
	if err != nil {
		return Task{}, fmt.Errorf("commit the task update: %w", err)
	}

	return s.GetTask(ctx, workspaceID, taskID)
}

// updateTaskRow writes a checked task input, with its tags, over the task's row inside the
// transaction. UpdateTask and the bulk update share it, so both write a task the same way.
func updateTaskRow(ctx context.Context, tx pgx.Tx, workspaceID, taskID uuid.UUID, in TaskInput) error {
	err := tx.QueryRow(ctx,
		`UPDATE tasks SET parent_id = $3, title = $4, description = $5, assignee_id = $6,
			status_id = $7, priority = $8::task_priority, starts_at = $9, ends_at = $10,
			duration_hours = $11, is_end_pinned = $12
		WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL
		RETURNING id`,
		taskID, workspaceID, in.ParentID, in.Title, in.Description, in.AssigneeID,
		in.StatusID, in.Priority, in.StartsAt, in.EndsAt, in.DurationHours, in.IsEndPinned,
	).Scan(&taskID)
	if pgNoRows(err) {
		return notFound("The task does not exist.")
	}

	if err != nil {
		return fmt.Errorf("update the task: %w", err)
	}

	return setTaskTags(ctx, tx, taskID, in.TagIDs)
}

// DeleteTask removes a task together with its subtasks, and the dependencies, tag links,
// external links and comments of all of them.
func (s *Service) DeleteTask(ctx context.Context, workspaceID, taskID uuid.UUID) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin the task delete: %w", err)
	}

	// Rolling back after a commit is a no-op, so this only cleans up when an error returns early.
	defer func() { _ = tx.Rollback(ctx) }()

	err = deleteTasks(ctx, tx, workspaceID, []uuid.UUID{taskID})
	if err != nil {
		return err
	}

	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("commit the task delete: %w", err)
	}

	return nil
}

// deleteTasks removes the tasks with their subtasks, and the dependencies, tag links, external
// links and comments of all of them, inside the transaction. It returns a not-found error when
// none of the tasks exists in the workspace. DeleteTask and the bulk delete share it.
func deleteTasks(ctx context.Context, tx pgx.Tx, workspaceID uuid.UUID, taskIDs []uuid.UUID) error {
	rows, err := tx.Query(ctx,
		`WITH RECURSIVE subtree AS (
			SELECT id FROM tasks WHERE id = ANY($1::uuid[]) AND workspace_id = $2 AND deleted_at IS NULL
			UNION
			SELECT t.id FROM tasks AS t
			INNER JOIN subtree AS s ON t.parent_id = s.id
			WHERE t.deleted_at IS NULL
		)
		UPDATE tasks SET deleted_at = now() WHERE id IN (SELECT id FROM subtree) RETURNING id::text`,
		uuidStrings(taskIDs), workspaceID,
	)
	if err != nil {
		return fmt.Errorf("delete the task and its subtasks: %w", err)
	}

	deleted, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return fmt.Errorf("read the deleted task IDs: %w", err)
	}

	if len(deleted) == 0 {
		return notFound("The task does not exist.")
	}

	for _, statement := range []string{
		`UPDATE task_dependencies SET deleted_at = now()
		WHERE deleted_at IS NULL AND (predecessor_id = ANY($1::uuid[]) OR successor_id = ANY($1::uuid[]))`,
		`UPDATE task_tags SET deleted_at = now() WHERE deleted_at IS NULL AND task_id = ANY($1::uuid[])`,
		`UPDATE external_links SET deleted_at = now() WHERE deleted_at IS NULL AND task_id = ANY($1::uuid[])`,
		`UPDATE task_comments SET deleted_at = now() WHERE deleted_at IS NULL AND task_id = ANY($1::uuid[])`,
	} {
		_, err = tx.Exec(ctx, statement, deleted)
		if err != nil {
			return fmt.Errorf("delete what belongs to the deleted tasks: %w", err)
		}
	}

	return nil
}

// setTaskTags makes the tags on a task exactly the given ones: it removes the others and adds the
// missing ones.
func setTaskTags(ctx context.Context, tx pgx.Tx, taskID uuid.UUID, tagIDs []uuid.UUID) error {
	ids := uuidStrings(uniqueIDs(tagIDs))

	_, err := tx.Exec(ctx,
		`UPDATE task_tags SET deleted_at = now()
		WHERE task_id = $1 AND deleted_at IS NULL AND NOT (tag_id = ANY($2::uuid[]))`,
		taskID, ids,
	)
	if err != nil {
		return fmt.Errorf("remove the old tags: %w", err)
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO task_tags (task_id, tag_id)
		SELECT $1, unnest($2::uuid[])
		ON CONFLICT (task_id, tag_id) WHERE deleted_at IS NULL DO NOTHING`,
		taskID, ids,
	)
	if err != nil {
		return fmt.Errorf("add the new tags: %w", err)
	}

	return nil
}
