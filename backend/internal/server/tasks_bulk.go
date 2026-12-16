package server

import (
	"context"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/tasks"
)

// toBulkTaskChanges converts the API's BulkTaskChanges to the service's. A field the client left
// out takes its empty value.
func toBulkTaskChanges(body api.BulkTaskChanges) tasks.BulkTaskChanges {
	changes := tasks.BulkTaskChanges{
		StatusID:   body.StatusId,
		AssigneeID: body.AssigneeId,
		ProjectID:  body.ProjectId,
		StartsAt:   body.StartsAt,
	}

	if body.Priority != nil {
		changes.Priority = string(*body.Priority)
	}

	if body.ClearAssignee != nil {
		changes.ClearAssignee = *body.ClearAssignee
	}

	if body.ClearProject != nil {
		changes.ClearProject = *body.ClearProject
	}

	if body.AddTagIds != nil {
		changes.AddTagIDs = *body.AddTagIds
	}

	if body.RemoveTagIds != nil {
		changes.RemoveTagIDs = *body.RemoveTagIds
	}

	return changes
}

// BulkUpdateTasks changes the same fields on many tasks, all or nothing.
func (s Server) BulkUpdateTasks(ctx context.Context, request api.BulkUpdateTasksRequestObject) (api.BulkUpdateTasksResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	list, err := s.Tasks.BulkUpdateTasks(ctx, request.WorkspaceId, request.Body.Ids, toBulkTaskChanges(request.Body.Changes))
	if err != nil {
		return nil, err
	}

	response := make(api.BulkUpdateTasks200JSONResponse, len(list))
	for i, task := range list {
		response[i] = toAPITask(task)
	}

	return response, nil
}

// BulkDeleteTasks removes many tasks with their subtasks, all or nothing.
func (s Server) BulkDeleteTasks(ctx context.Context, request api.BulkDeleteTasksRequestObject) (api.BulkDeleteTasksResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	err = s.Tasks.BulkDeleteTasks(ctx, request.WorkspaceId, request.Body.Ids)
	if err != nil {
		return nil, err
	}

	return api.BulkDeleteTasks204Response{}, nil
}
