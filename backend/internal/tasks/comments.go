package tasks

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// MaxCommentLength is the most characters a comment's body can have.
const MaxCommentLength = 4000

// Comment is a note a workspace member left on a task.
type Comment struct {
	// ID is the comment's primary key.
	ID uuid.UUID

	// TaskID is the task the comment is on.
	TaskID uuid.UUID

	// AuthorID is the user who wrote the comment.
	AuthorID uuid.UUID

	// AuthorName is the author's display name.
	AuthorName string

	// Body is the plain text of the comment.
	Body string

	// CreatedAt is when the comment was added.
	CreatedAt time.Time

	// UpdatedAt is when the comment last changed.
	UpdatedAt time.Time
}

// commentQuery selects the comments of a workspace with their authors' names. It takes the
// workspace ID, then a task ID and a comment ID that each narrow the result when not null.
const commentQuery = `
SELECT c.id, c.task_id, c.author_id, u.display_name, c.body, c.created_at, c.updated_at
FROM task_comments AS c
INNER JOIN users AS u ON u.id = c.author_id
WHERE c.workspace_id = $1 AND c.deleted_at IS NULL
	AND ($2::uuid IS NULL OR c.task_id = $2) AND ($3::uuid IS NULL OR c.id = $3)
ORDER BY c.created_at, c.id`

// scanComment reads one row of commentQuery.
func scanComment(row pgx.Row) (Comment, error) {
	var comment Comment

	err := row.Scan(
		&comment.ID, &comment.TaskID, &comment.AuthorID, &comment.AuthorName, &comment.Body,
		&comment.CreatedAt, &comment.UpdatedAt,
	)

	return comment, err
}

// checkCommentBody trims the body and checks it is not empty and not longer than
// MaxCommentLength characters.
func checkCommentBody(body string) (string, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return "", invalid("The comment cannot be empty.")
	}

	if utf8.RuneCountInString(body) > MaxCommentLength {
		return "", invalid("The comment can have at most %d characters.", MaxCommentLength)
	}

	return body, nil
}

// checkTaskExists checks that the task belongs to the workspace and is not deleted.
func (s *Service) checkTaskExists(ctx context.Context, workspaceID, taskID uuid.UUID) error {
	found, err := s.exists(ctx,
		`SELECT EXISTS (
			SELECT 1 FROM tasks WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL
		)`,
		taskID, workspaceID,
	)
	if err != nil {
		return err
	}

	if !found {
		return notFound("The task does not exist.")
	}

	return nil
}

// ListComments returns the comments on a task, oldest first.
func (s *Service) ListComments(ctx context.Context, workspaceID, taskID uuid.UUID) ([]Comment, error) {
	err := s.checkTaskExists(ctx, workspaceID, taskID)
	if err != nil {
		return nil, err
	}

	rows, err := s.pool.Query(ctx, commentQuery, workspaceID, taskID, nil)
	if err != nil {
		return nil, fmt.Errorf("list the comments: %w", err)
	}
	defer rows.Close()

	comments := []Comment{}

	for rows.Next() {
		comment, err := scanComment(rows)
		if err != nil {
			return nil, fmt.Errorf("read a comment: %w", err)
		}

		comments = append(comments, comment)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("list the comments: %w", err)
	}

	return comments, nil
}

// getComment returns one comment on a task.
func (s *Service) getComment(ctx context.Context, workspaceID, taskID, commentID uuid.UUID) (Comment, error) {
	comment, err := scanComment(s.pool.QueryRow(ctx, commentQuery, workspaceID, taskID, commentID))
	if pgNoRows(err) {
		return Comment{}, notFound("The comment does not exist.")
	}

	if err != nil {
		return Comment{}, fmt.Errorf("get the comment: %w", err)
	}

	return comment, nil
}

// CreateComment adds a comment by the user to a task.
func (s *Service) CreateComment(ctx context.Context, workspaceID, taskID, authorID uuid.UUID, body string) (Comment, error) {
	body, err := checkCommentBody(body)
	if err != nil {
		return Comment{}, err
	}

	err = s.checkTaskExists(ctx, workspaceID, taskID)
	if err != nil {
		return Comment{}, err
	}

	var commentID uuid.UUID

	err = s.pool.QueryRow(ctx,
		`INSERT INTO task_comments (workspace_id, task_id, author_id, body)
		VALUES ($1, $2, $3, $4)
		RETURNING id`,
		workspaceID, taskID, authorID, body,
	).Scan(&commentID)
	if err != nil {
		return Comment{}, fmt.Errorf("insert the comment: %w", err)
	}

	return s.getComment(ctx, workspaceID, taskID, commentID)
}

// UpdateComment changes the text of a comment. Only its author can.
func (s *Service) UpdateComment(ctx context.Context, workspaceID, taskID, commentID, userID uuid.UUID, body string) (Comment, error) {
	body, err := checkCommentBody(body)
	if err != nil {
		return Comment{}, err
	}

	comment, err := s.getComment(ctx, workspaceID, taskID, commentID)
	if err != nil {
		return Comment{}, err
	}

	if comment.AuthorID != userID {
		return Comment{}, forbidden("Only the author can change a comment.")
	}

	_, err = s.pool.Exec(ctx,
		`UPDATE task_comments SET body = $2 WHERE id = $1 AND deleted_at IS NULL`,
		commentID, body,
	)
	if err != nil {
		return Comment{}, fmt.Errorf("update the comment: %w", err)
	}

	return s.getComment(ctx, workspaceID, taskID, commentID)
}

// DeleteComment removes a comment. Only its author can.
func (s *Service) DeleteComment(ctx context.Context, workspaceID, taskID, commentID, userID uuid.UUID) error {
	comment, err := s.getComment(ctx, workspaceID, taskID, commentID)
	if err != nil {
		return err
	}

	if comment.AuthorID != userID {
		return forbidden("Only the author can delete a comment.")
	}

	_, err = s.pool.Exec(ctx,
		`UPDATE task_comments SET deleted_at = now() WHERE id = $1 AND deleted_at IS NULL`,
		commentID,
	)
	if err != nil {
		return fmt.Errorf("delete the comment: %w", err)
	}

	return nil
}
