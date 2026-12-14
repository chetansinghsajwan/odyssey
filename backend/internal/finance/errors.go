package finance

import (
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// ErrorKind says what went wrong in an Error, so the caller can pick a status code.
type ErrorKind int

// The kinds of Error.
const (
	// KindNotFound means a row the request names does not exist in the workspace.
	KindNotFound ErrorKind = iota + 1

	// KindInvalid means the request breaks a rule, such as a negative amount.
	KindInvalid

	// KindConflict means the request clashes with existing data, such as deleting an account that
	// transactions use.
	KindConflict
)

// Error is a failure the user caused and can fix. Its message is written for the user.
type Error struct {
	// Kind says what sort of failure it is.
	Kind ErrorKind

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

// uniqueViolation is the Postgres error code for breaking a unique index.
const uniqueViolation = "23505"

// isUniqueViolation reports whether an error is a unique-index violation.
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError

	return errors.As(err, &pgErr) && pgErr.Code == uniqueViolation
}

// isNoRows reports whether a single-row query found nothing.
func isNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}
