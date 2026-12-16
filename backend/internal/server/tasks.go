package server

import (
	"context"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/tasks"
)

// toAPITask converts a task to the API's Task.
func toAPITask(task tasks.Task) api.Task {
	return api.Task{
		Id:            task.ID,
		ParentId:      task.ParentID,
		Title:         task.Title,
		Description:   task.Description,
		AssigneeId:    task.AssigneeID,
		ProjectId:     task.ProjectID,
		StatusId:      task.StatusID,
		Priority:      api.Priority(task.Priority),
		StartsAt:      task.StartsAt,
		EndsAt:        task.EndsAt,
		DurationHours: task.DurationHours,
		IsEndPinned:   task.IsEndPinned,
		TagIds:        task.TagIDs,
		CreatedAt:     task.CreatedAt,
		UpdatedAt:     task.UpdatedAt,
	}
}

// toTaskInput converts the API's TaskInput to the service's. A field the client left out takes
// its empty value.
func toTaskInput(body *api.TaskInput) tasks.TaskInput {
	in := tasks.TaskInput{
		ParentID:      body.ParentId,
		Title:         body.Title,
		AssigneeID:    body.AssigneeId,
		ProjectID:     body.ProjectId,
		StatusID:      body.StatusId,
		StartsAt:      body.StartsAt,
		EndsAt:        body.EndsAt,
		DurationHours: body.DurationHours,

		ExpectedUpdatedAt: body.ExpectedUpdatedAt,
	}

	if body.Description != nil {
		in.Description = *body.Description
	}

	if body.Priority != nil {
		in.Priority = string(*body.Priority)
	}

	if body.IsEndPinned != nil {
		in.IsEndPinned = *body.IsEndPinned
	}

	if body.TagIds != nil {
		in.TagIDs = *body.TagIds
	}

	return in
}

// ListTasks returns every task of a workspace.
func (s Server) ListTasks(ctx context.Context, request api.ListTasksRequestObject) (api.ListTasksResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	list, err := s.Tasks.ListTasks(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	response := make(api.ListTasks200JSONResponse, len(list))
	for i, task := range list {
		response[i] = toAPITask(task)
	}

	return response, nil
}

// CreateTask adds a task to a workspace.
func (s Server) CreateTask(ctx context.Context, request api.CreateTaskRequestObject) (api.CreateTaskResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	task, err := s.Tasks.CreateTask(ctx, request.WorkspaceId, toTaskInput(request.Body))
	if err != nil {
		return nil, err
	}

	return api.CreateTask201JSONResponse(toAPITask(task)), nil
}

// GetTask returns one task.
func (s Server) GetTask(ctx context.Context, request api.GetTaskRequestObject) (api.GetTaskResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	task, err := s.Tasks.GetTask(ctx, request.WorkspaceId, request.TaskId)
	if err != nil {
		return nil, err
	}

	return api.GetTask200JSONResponse(toAPITask(task)), nil
}

// UpdateTask replaces all of a task's fields.
func (s Server) UpdateTask(ctx context.Context, request api.UpdateTaskRequestObject) (api.UpdateTaskResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	task, err := s.Tasks.UpdateTask(ctx, request.WorkspaceId, request.TaskId, toTaskInput(request.Body))
	if err != nil {
		return nil, err
	}

	return api.UpdateTask200JSONResponse(toAPITask(task)), nil
}

// DeleteTask removes a task with its subtasks and their dependencies.
func (s Server) DeleteTask(ctx context.Context, request api.DeleteTaskRequestObject) (api.DeleteTaskResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	err = s.Tasks.DeleteTask(ctx, request.WorkspaceId, request.TaskId)
	if err != nil {
		return nil, err
	}

	return api.DeleteTask204Response{}, nil
}
