package server

import (
	"context"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
)

// GetHealth tells Cloud Run and other callers that the server is up.
func (Server) GetHealth(_ context.Context, _ api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	return api.GetHealth200JSONResponse{Status: api.Ok}, nil
}
