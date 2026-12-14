package server

import (
	"context"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
)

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
		response[i] = api.Tag{Id: tag.ID, Name: tag.Name}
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

	return api.CreateTag201JSONResponse{Id: tag.ID, Name: tag.Name}, nil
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
