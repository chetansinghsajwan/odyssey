package server

import (
	"context"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/projects"
)

// toAPIDate converts an optional date to the API's, or nil.
func toAPIDate(date *time.Time) *openapi_types.Date {
	if date == nil {
		return nil
	}

	return &openapi_types.Date{Time: *date}
}

// toAPIProject converts a project to the API's Project.
func toAPIProject(project projects.Project) api.Project {
	return api.Project{
		Id:          project.ID,
		Name:        project.Name,
		Description: project.Description,
		Status:      api.ProjectStatus(project.Status),
		StartsOn:    toAPIDate(project.StartsOn),
		EndsOn:      toAPIDate(project.EndsOn),
		OwnerId:     project.OwnerID,
		ColorIndex:  project.ColorIndex,
		ParentId:    project.ParentID,
		CreatedAt:   project.CreatedAt,
		UpdatedAt:   project.UpdatedAt,
	}
}

// toProjectInput converts the API's ProjectInput to the service's. A field the client left out
// takes its empty value.
func toProjectInput(body *api.ProjectInput) projects.ProjectInput {
	in := projects.ProjectInput{
		Name:     body.Name,
		OwnerID:  body.OwnerId,
		ParentID: body.ParentId,

		ExpectedUpdatedAt: body.ExpectedUpdatedAt,
	}

	if body.Description != nil {
		in.Description = *body.Description
	}

	if body.Status != nil {
		in.Status = string(*body.Status)
	}

	if body.StartsOn != nil {
		in.StartsOn = &body.StartsOn.Time
	}

	if body.EndsOn != nil {
		in.EndsOn = &body.EndsOn.Time
	}

	if body.ColorIndex != nil {
		in.ColorIndex = *body.ColorIndex
	}

	return in
}

// ListProjects returns the projects of a workspace.
func (s Server) ListProjects(ctx context.Context, request api.ListProjectsRequestObject) (api.ListProjectsResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	var status string

	if request.Params.Status != nil {
		status = string(*request.Params.Status)
	}

	list, err := s.Projects.List(ctx, request.WorkspaceId, status)
	if err != nil {
		return nil, err
	}

	response := make(api.ListProjects200JSONResponse, len(list))
	for i, project := range list {
		response[i] = toAPIProject(project)
	}

	return response, nil
}

// CreateProject adds a project to a workspace.
func (s Server) CreateProject(ctx context.Context, request api.CreateProjectRequestObject) (api.CreateProjectResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	project, err := s.Projects.Create(ctx, request.WorkspaceId, toProjectInput(request.Body))
	if err != nil {
		return nil, err
	}

	return api.CreateProject201JSONResponse(toAPIProject(project)), nil
}

// UpdateProject replaces all of a project's fields.
func (s Server) UpdateProject(ctx context.Context, request api.UpdateProjectRequestObject) (api.UpdateProjectResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	project, err := s.Projects.Update(ctx, request.WorkspaceId, request.ProjectId, toProjectInput(request.Body))
	if err != nil {
		return nil, err
	}

	return api.UpdateProject200JSONResponse(toAPIProject(project)), nil
}

// DeleteProject removes a project. What used it stays, without a project.
func (s Server) DeleteProject(ctx context.Context, request api.DeleteProjectRequestObject) (api.DeleteProjectResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	err = s.Projects.Delete(ctx, request.WorkspaceId, request.ProjectId)
	if err != nil {
		return nil, err
	}

	return api.DeleteProject204Response{}, nil
}
