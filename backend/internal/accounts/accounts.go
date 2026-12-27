// Package accounts holds sign-up, sign-in and sessions: who a user is and whether a request is
// signed in. It talks to the database and knows nothing about HTTP.
package accounts

import (
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// The ways an account operation can fail for a reason the caller can show to the user.
var (
	// ErrInvalidEmail means the email address is not a valid address.
	ErrInvalidEmail = errors.New("the email address is not valid")

	// ErrPasswordTooShort means the password is shorter than minPasswordLen.
	ErrPasswordTooShort = errors.New("the password must have at least 8 characters")

	// ErrPasswordTooLong means the password is longer than maxPasswordLen.
	ErrPasswordTooLong = errors.New("the password must have at most 128 characters")

	// ErrInvalidTimeZone means the time zone name is not one the server knows.
	ErrInvalidTimeZone = errors.New("the time zone is not valid")

	// ErrEmailTaken means an account with this email already exists.
	ErrEmailTaken = errors.New("an account with this email already exists")

	// ErrInvalidCredentials means the email or the password is wrong. It does not say which, so it
	// cannot be used to find out which emails have accounts.
	ErrInvalidCredentials = errors.New("the email or the password is wrong")

	// ErrInvalidSession means the session token is unknown, expired or signed out.
	ErrInvalidSession = errors.New("the session is not valid")
)

// User is a person with an account.
type User struct {
	// ID is the user's primary key.
	ID uuid.UUID

	// Email is the user's primary email, in lowercase.
	Email string

	// DisplayName is the name shown to the user and to teammates.
	DisplayName string
}

// Service signs users up and in, and manages their sessions.
type Service struct {
	// pool is the database connection pool.
	pool *pgxpool.Pool
}

// New returns a Service that uses the pool.
func New(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

// IsInvalidInput reports whether an error means the email, the password or the time zone is not
// acceptable, which is the person's mistake and not a server fault.
func IsInvalidInput(err error) bool {
	return errors.Is(err, ErrInvalidEmail) ||
		errors.Is(err, ErrPasswordTooShort) ||
		errors.Is(err, ErrPasswordTooLong) ||
		errors.Is(err, ErrInvalidTimeZone)
}
