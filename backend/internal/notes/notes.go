// Package notes holds a user's journal: notes, each at its own point in time. It talks to the
// database and knows nothing about HTTP. A note belongs to the workspace it was written in, and
// only its author reads or changes it. The caller has already checked that the user belongs to
// the workspace.
package notes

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
	// KindNotFound means the note does not exist, or is not the user's.
	KindNotFound Kind = iota + 1

	// KindInvalid means the request breaks a rule, such as an empty note.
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

// Service reads and changes a user's notes.
type Service struct {
	// pool is the database connection pool.
	pool *pgxpool.Pool
}

// New returns a Service that uses the pool.
func New(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

// Note is one journal entry.
type Note struct {
	// ID is the note's primary key.
	ID uuid.UUID

	// Body is the text of the note.
	Body string

	// NotedAt is the point in time the note is about.
	NotedAt time.Time

	// CreatedAt is when the note was written.
	CreatedAt time.Time

	// UpdatedAt is when the note last changed.
	UpdatedAt time.Time
}

// NoteInput is what a client sends to write a note or replace one.
type NoteInput struct {
	// Body is the text of the note. It must not be empty.
	Body string

	// NotedAt is the point in time the note is about. Nil means now.
	NotedAt *time.Time
}
