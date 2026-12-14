package server

import (
	"context"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/tasks"
)

// toAPIDependency converts a dependency to the API's Dependency.
func toAPIDependency(dependency tasks.Dependency) api.Dependency {
	return api.Dependency{
		Id:            dependency.ID,
		PredecessorId: dependency.PredecessorID,
		SuccessorId:   dependency.SuccessorID,
		Type:          api.DependencyType(dependency.Type),
		LagHours:      dependency.LagHours,
	}
}

// ListDependencies returns the dependencies between a workspace's tasks.
func (s Server) ListDependencies(ctx context.Context, request api.ListDependenciesRequestObject) (api.ListDependenciesResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	list, err := s.Tasks.ListDependencies(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	response := make(api.ListDependencies200JSONResponse, len(list))
	for i, dependency := range list {
		response[i] = toAPIDependency(dependency)
	}

	return response, nil
}

// CreateDependency makes one task wait for another.
func (s Server) CreateDependency(ctx context.Context, request api.CreateDependencyRequestObject) (api.CreateDependencyResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	body := request.Body

	in := tasks.DependencyInput{PredecessorID: body.PredecessorId, SuccessorID: body.SuccessorId}

	if body.Type != nil {
		in.Type = string(*body.Type)
	}

	if body.LagHours != nil {
		in.LagHours = *body.LagHours
	}

	dependency, err := s.Tasks.CreateDependency(ctx, request.WorkspaceId, in)
	if err != nil {
		return nil, err
	}

	return api.CreateDependency201JSONResponse(toAPIDependency(dependency)), nil
}

// DeleteDependency removes a dependency.
func (s Server) DeleteDependency(ctx context.Context, request api.DeleteDependencyRequestObject) (api.DeleteDependencyResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	err = s.Tasks.DeleteDependency(ctx, request.WorkspaceId, request.DependencyId)
	if err != nil {
		return nil, err
	}

	return api.DeleteDependency204Response{}, nil
}
