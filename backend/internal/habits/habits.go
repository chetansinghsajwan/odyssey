// Package habits holds a user's daily habits and the days each one was done. It talks to the
// database and knows nothing about HTTP. A habit is private to its owner. The caller has already
// checked that the user belongs to the workspace.
package habits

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
	// KindNotFound means the habit does not exist, or is not the user's.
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

// Service reads and changes a user's habits.
type Service struct {
	// pool is the database connection pool.
	pool *pgxpool.Pool
}

// New returns a Service that uses the pool.
func New(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

// Habit is something a user does every day.
type Habit struct {
	// ID is the habit's primary key.
	ID uuid.UUID

	// Name is the name shown to the user.
	Name string

	// DoneOn are the days in the asked range on which the habit was done, oldest first. Each is
	// midnight UTC of the calendar day.
	DoneOn []time.Time

	// CreatedAt is when the habit was added.
	CreatedAt time.Time
}
