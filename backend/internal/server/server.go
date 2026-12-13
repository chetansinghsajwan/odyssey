// Package server builds the HTTP handler that serves the Odyssey REST API.
package server

import (
	"net/http"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
)

// Server implements every operation of the API. The operations are declared by the generated
// api.StrictServerInterface, which comes from api/openapi.yaml, the source of truth for the API.
type Server struct{}

// New returns the handler for every route of the API.
func New() http.Handler {
	handler := api.NewStrictHandler(Server{}, nil)

	return api.HandlerFromMux(handler, http.NewServeMux())
}
