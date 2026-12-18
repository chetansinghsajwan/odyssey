// Package projects holds the projects of a workspace. A project groups tasks, transactions and
// time entries. It talks to the database and knows nothing about HTTP. Every method takes the
// workspace and only touches that workspace's rows; the caller has already checked that the user
// belongs to it. The tasks and finance packages link their rows to a project themselves.
package projects

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Kind says what went wrong in an Error, so the caller can pick a status code.
type Kind int

// The kinds of Error.
const (
	// KindNotFound means a row the request names does not exist in the workspace.
	KindNotFound Kind = iota + 1

	// KindInvalid means the request breaks a rule, such as an empty name.
	KindInvalid

	// KindConflict means the request clashes with existing data, such as a duplicate name.
	KindConflict
)

// Error is a failure the user caused and can fix. Its message is written for the user.
type Error struct {
	// Kind says what sort of failure it is.
	Kind Kind

	// Message is what to show the user.
	Message string
}

// Error returns the message.
func (e *Error) Error() string {
	return e.Message
}

// notFound returns a KindNotFound error.
func notFound(format string, args ...any) *Error {
	return &Error{Kind: KindNotFound, Message: fmt.Sprintf(format, args...)}
}

// invalid returns a KindInvalid error.
func invalid(format string, args ...any) *Error {
	return &Error{Kind: KindInvalid, Message: fmt.Sprintf(format, args...)}
}

// conflict returns a KindConflict error.
func conflict(format string, args ...any) *Error {
	return &Error{Kind: KindConflict, Message: fmt.Sprintf(format, args...)}
}

// The statuses a project has.
const (
	// StatusActive is a project that is being worked on.
	StatusActive = "active"

	// StatusArchived is a project that is done with. Rows can still be linked to it.
	StatusArchived = "archived"
)

// Service reads and changes a workspace's projects.
type Service struct {
	// pool is the database connection pool.
	pool *pgxpool.Pool
}

// New returns a Service that uses the pool.
func New(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

// Project groups tasks, transactions and time entries.
type Project struct {
	// ID is the project's primary key.
	ID uuid.UUID

	// Name is the name shown to the user.
	Name string

	// Description says more about the project.
	Description string

	// Status is active or archived.
	Status string

	// StartsOn is the first date of the project, or nil. Dates are held as midnight UTC.
	StartsOn *time.Time

	// EndsOn is the last date of the project, or nil. It is never before StartsOn.
	EndsOn *time.Time

	// OwnerID is the member who owns the project, or nil.
	OwnerID *uuid.UUID

	// ColorIndex is which of the six colors the project uses, 1 to 6.
	ColorIndex int

	// ParentID is the project this one sits inside, or nil for a top-level project.
	ParentID *uuid.UUID

	// CreatedAt is when the project was created.
	CreatedAt time.Time

	// UpdatedAt is when the project last changed.
	UpdatedAt time.Time
}

// ProjectInput is what a client sends to create a project or replace all of its fields.
type ProjectInput struct {
	// Name is the name shown to the user. It must not be empty.
	Name string

	// Description says more about the project.
	Description string

	// Status is active or archived. Empty means active.
	Status string

	// StartsOn is the first date, or nil.
	StartsOn *time.Time

	// EndsOn is the last date, or nil. It must not be before StartsOn.
	EndsOn *time.Time

	// OwnerID is the owner, or nil. The owner must be a member of the workspace.
	OwnerID *uuid.UUID

	// ColorIndex is which of the six colors the project uses, 1 to 6. Zero means 1.
	ColorIndex int

	// ParentID is the project to sit inside, or nil. It must be a project of the workspace, and
	// not the project itself or one of its sub-projects.
	ParentID *uuid.UUID

	// ExpectedUpdatedAt is the UpdatedAt of the project the client edited. An update fails with a
	// conflict when the stored project changed since. Nil skips the check, and a create ignores it.
	ExpectedUpdatedAt *time.Time
}
