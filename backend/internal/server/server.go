// Package server builds the HTTP handler that serves the Odyssey REST API.
package server

import (
	"context"
	"net/http"
	"time"

	"github.com/chetansinghsajwan/odyssey/backend/internal/accounts"
	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/avatars"
	"github.com/chetansinghsajwan/odyssey/backend/internal/finance"
	"github.com/chetansinghsajwan/odyssey/backend/internal/habits"
	"github.com/chetansinghsajwan/odyssey/backend/internal/mood"
	"github.com/chetansinghsajwan/odyssey/backend/internal/notes"
	"github.com/chetansinghsajwan/odyssey/backend/internal/projects"
	"github.com/chetansinghsajwan/odyssey/backend/internal/ratelimit"
	"github.com/chetansinghsajwan/odyssey/backend/internal/tasks"
	"github.com/chetansinghsajwan/odyssey/backend/internal/timeentries"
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

	// Projects holds the projects of a workspace.
	Projects *projects.Service

	// Notes holds the journal notes of a user.
	Notes *notes.Service

	// TimeEntries holds the tracked time of a user and the timers that run now.
	TimeEntries *timeentries.Service

	// Habits holds the daily habits of a user and the days they were done.
	Habits *habits.Service

	// Mood holds the mood log of a user.
	Mood *mood.Service

	// Avatars holds users' profile pictures.
	Avatars *avatars.Service

	// Social signs users in with providers such as Google. Leave it zero to turn that off.
	Social SocialSignIn

	// CORSOrigins are the origins whose browser pages may call the API. Without any, no page
	// from another origin can.
	CORSOrigins []string

	// TrustedProxy is true when a proxy in front of the server sets X-Forwarded-For, so the
	// client address for rate limiting is read from it and not from the connection.
	TrustedProxy bool
}

// authLimits are the sign-in and sign-up attempts one client address and one email may make. The
// numbers allow a person who mistypes, and stop a script from trying passwords.
type authLimits struct {
	// byAddress limits attempts from one client address: 10 at once, then one every 6 seconds.
	byAddress *ratelimit.Limiter

	// byEmail limits attempts on one email: 5 at once, then one every 12 seconds.
	byEmail *ratelimit.Limiter
}

// newAuthLimits returns limits with no attempts counted yet.
func newAuthLimits() *authLimits {
	return &authLimits{
		byAddress: ratelimit.New(10, 6*time.Second),
		byEmail:   ratelimit.New(5, 12*time.Second),
	}
}

// Server implements every operation of the API. The operations are declared by the generated
// api.StrictServerInterface, which comes from api/openapi.yaml, the source of truth for the API.
type Server struct {
	// Dependencies are the services the handlers call.
	Dependencies

	// limits count the sign-in and sign-up attempts.
	limits *authLimits
}

// New returns the handler for every route of the API.
func New(dependencies Dependencies) http.Handler {
	server := Server{Dependencies: dependencies, limits: newAuthLimits()}

	handler := api.NewStrictHandlerWithOptions(
		server,
		[]api.StrictMiddlewareFunc{server.requireSession},
		api.StrictHTTPServerOptions{
			RequestErrorHandlerFunc:  writeBadRequest,
			ResponseErrorHandlerFunc: writeError,
		},
	)

	routes := api.HandlerFromMux(handler, http.NewServeMux())

	return logRequests(withCORS(dependencies.CORSOrigins, limitRequests(routes)))
}
