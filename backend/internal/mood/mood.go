// Package mood holds a user's mood log: how they felt at a point in time, from 1 to 5, with an
// optional note. It talks to the database and knows nothing about HTTP. An entry is private to
// its author. The caller has already checked that the user belongs to the workspace.
package mood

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
	// KindNotFound means the entry does not exist, or is not the user's.
	KindNotFound Kind = iota + 1

	// KindInvalid means the request breaks a rule, such as a level of 9.
	KindInvalid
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

// Service reads and changes a user's mood entries.
type Service struct {
	// pool is the database connection pool.
	pool *pgxpool.Pool
}

// New returns a Service that uses the pool.
func New(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

// Entry is how the user felt at a point in time.
type Entry struct {
	// ID is the entry's primary key.
	ID uuid.UUID

	// Level is the mood from 1 (worst) to 5 (best).
	Level int

	// Note says more, or is empty.
	Note string

	// LoggedAt is the point in time the mood is about.
	LoggedAt time.Time

	// UpdatedAt is when the entry last changed.
	UpdatedAt time.Time
}

// EntryInput is what a client sends to log a mood or replace an entry.
type EntryInput struct {
	// Level is the mood from 1 (worst) to 5 (best).
	Level int

	// Note says more. It may be empty.
	Note string

	// LoggedAt is the point in time the mood is about. Nil means now.
	LoggedAt *time.Time
}
