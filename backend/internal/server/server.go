// Package server builds the HTTP handler that serves the Odyssey REST API.
package server

import (
	"context"
	"net/http"

	"github.com/chetansinghsajwan/odyssey/backend/internal/accounts"
	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/finance"
	"github.com/chetansinghsajwan/odyssey/backend/internal/tasks"
	"github.com/chetansinghsajwan/odyssey/backend/internal/workspaces"
)

// Pinger checks that the database answers. The connection pool implements it, and tests use a fake.
type Pinger interface {
	// Ping returns an error when the database cannot be reached.
	Ping(ctx context.Context) error
}

// Dependencies are the services the API's handlers use. A test that only needs some routes can
// leave the others nil.
type Dependencies struct {
	// Database is checked by the readiness route.
	Database Pinger

	// Accounts signs users up and in and checks their sessions.
	Accounts *accounts.Service

	// Workspaces tells which workspaces a user belongs to.
	Workspaces *workspaces.Store

	// Tasks holds the statuses, tags, tasks and dependencies of a workspace.
	Tasks *tasks.Service

	// Finance holds the accounts, categories, transactions, recurring rules and budgets of a
	// workspace, and builds its report.
	Finance *finance.Service
}

// Server implements every operation of the API. The operations are declared by the generated
// api.StrictServerInterface, which comes from api/openapi.yaml, the source of truth for the API.
type Server struct {
	// Dependencies are the services the handlers call.
	Dependencies
}

// New returns the handler for every route of the API.
func New(dependencies Dependencies) http.Handler {
	server := Server{Dependencies: dependencies}

	handler := api.NewStrictHandlerWithOptions(
		server,
		[]api.StrictMiddlewareFunc{server.requireSession},
		api.StrictHTTPServerOptions{
			RequestErrorHandlerFunc:  writeBadRequest,
			ResponseErrorHandlerFunc: writeError,
		},
	)

	return api.HandlerFromMux(handler, http.NewServeMux())
}
