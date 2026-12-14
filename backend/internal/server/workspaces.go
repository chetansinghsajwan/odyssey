package server

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/tasks"
)

// authorize checks that the signed-in user belongs to the workspace. A workspace the user does not
// belong to answers like one that does not exist, so a user cannot tell which IDs are taken.
func (s Server) authorize(ctx context.Context, workspaceID uuid.UUID) error {
	user, ok := currentUser(ctx)
	if !ok {
		// The session middleware sets the user for every route that is not public, so this is a
		// mistake in the code and not something the client did.
		return errors.New("authorize ran without a user in the context")
	}

	isMember, err := s.Workspaces.IsMember(ctx, workspaceID, user.ID)
	if err != nil {
		return err
	}

	if !isMember {
		return &tasks.Error{Kind: tasks.KindNotFound, Message: "The workspace does not exist."}
	}

	return nil
}

// ListWorkspaces returns the workspaces the signed-in user belongs to.
func (s Server) ListWorkspaces(ctx context.Context, _ api.ListWorkspacesRequestObject) (api.ListWorkspacesResponseObject, error) {
	user, ok := currentUser(ctx)
	if !ok {
		return nil, errors.New("list-workspaces ran without a user in the context")
	}

	list, err := s.Workspaces.ListForUser(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	response := make(api.ListWorkspaces200JSONResponse, len(list))
	for i, workspace := range list {
		response[i] = api.Workspace{
			Id:         workspace.ID,
			Name:       workspace.Name,
			IsPersonal: workspace.IsPersonal,
			TimeZone:   workspace.TimeZone,
		}
	}

	return response, nil
}
