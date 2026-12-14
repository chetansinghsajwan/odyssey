// Package server builds the HTTP handler that serves the Odyssey REST API.
package server

import (
	"context"
	"net/http"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
)

// Pinger checks that the database answers. The connection pool implements it, and tests use a fake.
type Pinger interface {
	// Ping returns an error when the database cannot be reached.
	Ping(ctx context.Context) error
}

// Server implements every operation of the API. The operations are declared by the generated
// api.StrictServerInterface, which comes from api/openapi.yaml, the source of truth for the API.
type Server struct {
	// database is checked by the readiness route.
	database Pinger
}

// New returns the handler for every route of the API.
func New(database Pinger) http.Handler {
	handler := api.NewStrictHandler(Server{database: database}, nil)

	return api.HandlerFromMux(handler, http.NewServeMux())
}
