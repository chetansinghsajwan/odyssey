// Package server builds the HTTP handler that serves the Odyssey REST API.
package server

import "net/http"

// New returns the handler for every route of the API. The routes are described by
// api/openapi.yaml, which is the source of truth for the API.
func New() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handleHealth)

	return mux
}
