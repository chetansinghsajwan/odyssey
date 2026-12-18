// Package tasks holds the planning data of a workspace: statuses, tags, tasks with their subtasks
// and schedule, the comments on tasks, and the dependencies between tasks. It talks to the
// database and knows nothing about HTTP. Every method takes the workspace and only touches that
// workspace's rows; the caller has already checked that the user belongs to it.
package tasks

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

	// KindInvalid means the request breaks a rule, such as an empty title.
	KindInvalid

	// KindConflict means the request clashes with existing data, such as a duplicate name.
	KindConflict

	// KindForbidden means the user is signed in and in the workspace but may not do this, such
	// as changing another user's comment.
	KindForbidden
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

// forbidden returns a KindForbidden error.
func forbidden(format string, args ...any) *Error {
	return &Error{Kind: KindForbidden, Message: fmt.Sprintf(format, args...)}
}

// Service reads and changes a workspace's statuses, tags, tasks, comments and dependencies.
type Service struct {
	// pool is the database connection pool.
	pool *pgxpool.Pool
}

// New returns a Service that uses the pool.
func New(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

// Status is a column of the board, such as "In progress".
type Status struct {
	// ID is the status's primary key.
	ID uuid.UUID

	// Name is the name shown on the board.
	Name string

	// Category is to_do, in_progress or done. Reports and sync use it to tell what a status means.
	Category string

	// Position is the order of the column on the board, lowest first.
	Position int
}

// StatusInput is what a client sends to create or change a status.
type StatusInput struct {
	// Name is the name shown on the board.
	Name string

	// Category is to_do, in_progress or done.
	Category string

	// Position is the order of the column on the board, lowest first.
	Position int
}

// Tag is a label that tasks (and later transactions) can carry.
type Tag struct {
	// ID is the tag's primary key.
	ID uuid.UUID

	// Name is the label.
	Name string

	// Color is the "#rrggbb" color the user picked, or empty for the default tag color.
	Color string
}

// Task is a piece of work.
type Task struct {
	// ID is the task's primary key.
	ID uuid.UUID

	// ParentID is the task this one is a subtask of, or nil for a top-level task.
	ParentID *uuid.UUID

	// Title is a short name for the task.
	Title string

	// Description says more about the task.
	Description string

	// AssigneeID is the user doing the task, or nil when nobody is.
	AssigneeID *uuid.UUID

	// ProjectID is the project the task belongs to, or nil when it has none.
	ProjectID *uuid.UUID

	// StatusID is the board column the task is in.
	StatusID uuid.UUID

	// Priority is none, low, medium, high or urgent.
	Priority string

	// StartsAt is when the task starts, or nil when it is not scheduled.
	StartsAt *time.Time

	// EndsAt is when the task ends, or nil when it is not scheduled.
	EndsAt *time.Time

	// DurationHours is the length of the task in hours of working time, or nil when not set.
	DurationHours *float64

	// IsEndPinned is true when the user chose the end, so the duration follows from it. When it is
	// false the end follows from the start and the duration.
	IsEndPinned bool

	// TagIDs are the tags on the task.
	TagIDs []uuid.UUID

	// CreatedAt is when the task was created.
	CreatedAt time.Time

	// UpdatedAt is when the task last changed.
	UpdatedAt time.Time
}

// TaskInput is what a client sends to create a task or replace all of a task's fields.
type TaskInput struct {
	// ParentID is the parent task, or nil for a top-level task.
	ParentID *uuid.UUID

	// Title is a short name for the task. It must not be empty.
	Title string

	// Description says more about the task.
	Description string

	// AssigneeID is the user doing the task, or nil.
	AssigneeID *uuid.UUID

	// ProjectID is the project of the task, or nil. The project must be a live one of the
	// workspace, and may be archived.
	ProjectID *uuid.UUID

	// StatusID is the board column the task is in.
	StatusID uuid.UUID

	// Priority is none, low, medium, high or urgent. Empty means none.
	Priority string

	// StartsAt is when the task starts, or nil.
	StartsAt *time.Time

	// EndsAt is when the task ends. It is used when IsEndPinned is set, or when there is no
	// duration.
	EndsAt *time.Time

	// DurationHours is the length in hours of working time. When the end is not pinned, it sets
	// the end.
	DurationHours *float64

	// IsEndPinned says the end is fixed and the duration follows from it.
	IsEndPinned bool

	// TagIDs are the tags to put on the task.
	TagIDs []uuid.UUID

	// ExpectedUpdatedAt is the UpdatedAt of the task the client edited. An update fails with a
	// conflict when the stored task changed since. Nil skips the check, and a create ignores it.
	ExpectedUpdatedAt *time.Time
}

// Dependency says one task waits for another.
type Dependency struct {
	// ID is the dependency's primary key.
	ID uuid.UUID

	// PredecessorID is the task that comes first.
	PredecessorID uuid.UUID

	// SuccessorID is the task that waits.
	SuccessorID uuid.UUID

	// Type is finish_to_start, start_to_start, finish_to_finish or start_to_finish.
	Type string

	// LagHours is the wait between the two, in hours of working time. A negative lag lets the
	// successor start before the predecessor ends.
	LagHours float64
}

// DependencyInput is what a client sends to create a dependency.
type DependencyInput struct {
	// PredecessorID is the task that comes first.
	PredecessorID uuid.UUID

	// SuccessorID is the task that waits.
	SuccessorID uuid.UUID

	// Type is finish_to_start, start_to_start, finish_to_finish or start_to_finish. Empty means
	// finish_to_start.
	Type string

	// LagHours is the wait between the two, in hours of working time.
	LagHours float64
}
