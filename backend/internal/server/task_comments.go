package server

import (
	"context"
	"errors"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/tasks"
)

// toAPIComment converts a comment to the API's Comment.
func toAPIComment(comment tasks.Comment) api.Comment {
	return api.Comment{
		Id:         comment.ID,
		TaskId:     comment.TaskID,
		AuthorId:   comment.AuthorID,
		AuthorName: comment.AuthorName,
		Body:       comment.Body,
		CreatedAt:  comment.CreatedAt,
		UpdatedAt:  comment.UpdatedAt,
	}
}

// ListTaskComments returns the comments on a task, oldest first.
func (s Server) ListTaskComments(ctx context.Context, request api.ListTaskCommentsRequestObject) (api.ListTaskCommentsResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	list, err := s.Tasks.ListComments(ctx, request.WorkspaceId, request.TaskId)
	if err != nil {
		return nil, err
	}

	response := make(api.ListTaskComments200JSONResponse, len(list))
	for i, comment := range list {
		response[i] = toAPIComment(comment)
	}

	return response, nil
}

// CreateTaskComment adds a comment by the signed-in user to a task.
func (s Server) CreateTaskComment(ctx context.Context, request api.CreateTaskCommentRequestObject) (api.CreateTaskCommentResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	user, ok := currentUser(ctx)
	if !ok {
		return nil, errors.New("create-task-comment ran without a user in the context")
	}

	comment, err := s.Tasks.CreateComment(ctx, request.WorkspaceId, request.TaskId, user.ID, request.Body.Body)
	if err != nil {
		return nil, err
	}

	return api.CreateTaskComment201JSONResponse(toAPIComment(comment)), nil
}

// UpdateTaskComment changes the text of a comment. Only its author can.
func (s Server) UpdateTaskComment(ctx context.Context, request api.UpdateTaskCommentRequestObject) (api.UpdateTaskCommentResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	user, ok := currentUser(ctx)
	if !ok {
		return nil, errors.New("update-task-comment ran without a user in the context")
	}

	comment, err := s.Tasks.UpdateComment(ctx, request.WorkspaceId, request.TaskId, request.CommentId, user.ID, request.Body.Body)
	if err != nil {
		return nil, err
	}

	return api.UpdateTaskComment200JSONResponse(toAPIComment(comment)), nil
}

// DeleteTaskComment removes a comment. Only its author can.
func (s Server) DeleteTaskComment(ctx context.Context, request api.DeleteTaskCommentRequestObject) (api.DeleteTaskCommentResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	user, ok := currentUser(ctx)
	if !ok {
		return nil, errors.New("delete-task-comment ran without a user in the context")
	}

	err = s.Tasks.DeleteComment(ctx, request.WorkspaceId, request.TaskId, request.CommentId, user.ID)
	if err != nil {
		return nil, err
	}

	return api.DeleteTaskComment204Response{}, nil
}
