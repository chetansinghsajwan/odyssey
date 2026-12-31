// Package timeentries holds a user's tracked time: entries with a start and a duration, which may
// be linked to a task, and the timers that run now, of which there may be several. It talks to the database and
// knows nothing about HTTP. An entry belongs to the workspace it was tracked in, and only its
// owner reads or changes it. The caller has already checked that the user belongs to the workspace.
package timeentries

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
	// KindNotFound means the entry or the task does not exist, or is not the user's.
	KindNotFound Kind = iota + 1

	// KindInvalid means the request breaks a rule, such as a zero duration.
	KindInvalid

	// KindConflict means the change clashes with the state of the entry, such as stopping an
	// entry that is not running.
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

// Service reads and changes a user's time entries.
type Service struct {
	// pool is the database connection pool.
	pool *pgxpool.Pool
}

// New returns a Service that uses the pool.
func New(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

// Entry is one stretch of tracked time, or the running timer.
type Entry struct {
	// ID is the entry's primary key.
	ID uuid.UUID

	// TaskID is the task the time was spent on. Nil means no task.
	TaskID *uuid.UUID

	// ProjectID is the project the time belongs to. Nil means no project.
	ProjectID *uuid.UUID

	// Description says what the time was spent on.
	Description string

	// StartedAt is when the work began.
	StartedAt time.Time

	// DurationSeconds is how long the work took. Nil while the timer runs.
	DurationSeconds *int64

	// IsRunning is true for a timer that has not been stopped, paused or not.
	IsRunning bool

	// PausedAt is when the running timer was paused. Nil unless it is paused now.
	PausedAt *time.Time

	// PausedSeconds is how long the running timer spent in its earlier pauses. A finished entry
	// has 0, as its duration already leaves them out.
	PausedSeconds int64

	// CreatedAt is when the entry was written.
	CreatedAt time.Time

	// UpdatedAt is when the entry last changed.
	UpdatedAt time.Time
}

// EntryInput is what a client sends to add a finished entry or replace one.
type EntryInput struct {
	// TaskID is the task the time was spent on. Nil means no task.
	TaskID *uuid.UUID

	// ProjectID is the project the time belongs to. Nil means no project. The project must be a
	// live one of the workspace, and may be archived.
	ProjectID *uuid.UUID

	// Description says what the time was spent on. It may be empty.
	Description string

	// StartedAt is when the work began.
	StartedAt time.Time

	// DurationSeconds is how long the work took. It must be above zero.
	DurationSeconds int64
}

// StartInput is what a client sends to start a timer.
type StartInput struct {
	// TaskID is the task the time is spent on. Nil means no task.
	TaskID *uuid.UUID

	// ProjectID is the project the time belongs to. Nil means no project.
	ProjectID *uuid.UUID

	// Description says what the time is spent on. It may be empty.
	Description string
}
