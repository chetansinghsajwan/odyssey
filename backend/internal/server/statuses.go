package server

import (
	"context"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/tasks"
)

// toAPIStatus converts a status to the API's Status.
func toAPIStatus(status tasks.Status) api.Status {
	return api.Status{
		Id:       status.ID,
		Name:     status.Name,
		Category: api.StatusCategory(status.Category),
		Position: status.Position,
	}
}

// toStatusInput converts the API's StatusInput to the service's.
func toStatusInput(body *api.StatusInput) tasks.StatusInput {
	return tasks.StatusInput{Name: body.Name, Category: string(body.Category), Position: body.Position}
}

// ListStatuses returns the board columns of a workspace.
func (s Server) ListStatuses(ctx context.Context, request api.ListStatusesRequestObject) (api.ListStatusesResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	list, err := s.Tasks.ListStatuses(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	response := make(api.ListStatuses200JSONResponse, len(list))
	for i, status := range list {
		response[i] = toAPIStatus(status)
	}

	return response, nil
}

// CreateStatus adds a status to a workspace.
func (s Server) CreateStatus(ctx context.Context, request api.CreateStatusRequestObject) (api.CreateStatusResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	status, err := s.Tasks.CreateStatus(ctx, request.WorkspaceId, toStatusInput(request.Body))
	if err != nil {
		return nil, err
	}

	return api.CreateStatus201JSONResponse(toAPIStatus(status)), nil
}

// UpdateStatus replaces a status's name, category and position.
func (s Server) UpdateStatus(ctx context.Context, request api.UpdateStatusRequestObject) (api.UpdateStatusResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	status, err := s.Tasks.UpdateStatus(ctx, request.WorkspaceId, request.StatusId, toStatusInput(request.Body))
	if err != nil {
		return nil, err
	}

	return api.UpdateStatus200JSONResponse(toAPIStatus(status)), nil
}

// DeleteStatus removes a status that has no tasks.
func (s Server) DeleteStatus(ctx context.Context, request api.DeleteStatusRequestObject) (api.DeleteStatusResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	err = s.Tasks.DeleteStatus(ctx, request.WorkspaceId, request.StatusId)
	if err != nil {
		return nil, err
	}

	return api.DeleteStatus204Response{}, nil
}
