package server

import (
	"context"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/tasks"
)

// apiTag converts a tag to its API form, leaving the color out when the tag has none.
func apiTag(tag tasks.Tag) api.Tag {
	result := api.Tag{Id: tag.ID, Name: tag.Name}

	if tag.Color != "" {
		result.Color = &tag.Color
	}

	return result
}

// ListTags returns the tags of a workspace.
func (s Server) ListTags(ctx context.Context, request api.ListTagsRequestObject) (api.ListTagsResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	list, err := s.Tasks.ListTags(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	response := make(api.ListTags200JSONResponse, len(list))
	for i, tag := range list {
		response[i] = apiTag(tag)
	}

	return response, nil
}

// CreateTag adds a tag to a workspace.
func (s Server) CreateTag(ctx context.Context, request api.CreateTagRequestObject) (api.CreateTagResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	tag, err := s.Tasks.CreateTag(ctx, request.WorkspaceId, request.Body.Name)
	if err != nil {
		return nil, err
	}

	return api.CreateTag201JSONResponse(apiTag(tag)), nil
}

// UpdateTag renames a tag and sets its color.
func (s Server) UpdateTag(ctx context.Context, request api.UpdateTagRequestObject) (api.UpdateTagResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	color := ""
	if request.Body.Color != nil {
		color = *request.Body.Color
	}

	tag, err := s.Tasks.UpdateTag(ctx, request.WorkspaceId, request.TagId, request.Body.Name, color)
	if err != nil {
		return nil, err
	}

	return api.UpdateTag200JSONResponse(apiTag(tag)), nil
}

// DeleteTag removes a tag from a workspace and from its tasks.
func (s Server) DeleteTag(ctx context.Context, request api.DeleteTagRequestObject) (api.DeleteTagResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	err = s.Tasks.DeleteTag(ctx, request.WorkspaceId, request.TagId)
	if err != nil {
		return nil, err
	}

	return api.DeleteTag204Response{}, nil
}
