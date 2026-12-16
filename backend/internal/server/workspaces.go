package server

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/tasks"
	"github.com/chetansinghsajwan/odyssey/backend/internal/workspaces"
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

// toAPIWorkspace converts a workspace to the API's Workspace.
func toAPIWorkspace(workspace workspaces.Workspace) api.Workspace {
	return api.Workspace{
		Id:           workspace.ID,
		Name:         workspace.Name,
		IsPersonal:   workspace.IsPersonal,
		TimeZone:     workspace.TimeZone,
		CurrencyCode: workspace.CurrencyCode,
	}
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
		response[i] = toAPIWorkspace(workspace)
	}

	return response, nil
}

// UpdateWorkspace changes the workspace's settings. Any member may.
func (s Server) UpdateWorkspace(ctx context.Context, request api.UpdateWorkspaceRequestObject) (api.UpdateWorkspaceResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	currencyCode := request.Body.CurrencyCode
	if currencyCode != nil && !workspaces.IsCurrencyCode(*currencyCode) {
		return nil, &tasks.Error{Kind: tasks.KindInvalid, Message: "The currency code must be three capital letters, such as USD."}
	}

	workspace, err := s.Workspaces.UpdateSettings(ctx, request.WorkspaceId, currencyCode)
	if err != nil {
		return nil, err
	}

	return api.UpdateWorkspace200JSONResponse(toAPIWorkspace(workspace)), nil
}
