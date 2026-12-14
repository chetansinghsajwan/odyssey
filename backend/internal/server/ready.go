package server

import (
	"context"
	"log/slog"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
)

// GetReady tells callers whether the server can reach its database, so a deploy or a load
// balancer does not send traffic to a server that cannot serve it.
func (s Server) GetReady(ctx context.Context, _ api.GetReadyRequestObject) (api.GetReadyResponseObject, error) {
	err := s.Database.Ping(ctx)
	if err != nil {
		slog.Error("database is not ready", "error", err)

		return api.GetReady503JSONResponse{Status: api.Unavailable}, nil
	}

	return api.GetReady200JSONResponse{Status: api.Ok}, nil
}
