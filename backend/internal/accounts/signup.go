package accounts

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/chetansinghsajwan/odyssey/backend/internal/auth"
	"github.com/chetansinghsajwan/odyssey/backend/internal/workspaces"
)

// The password length limits, counted in characters. The upper limit stops someone from making the
// server hash a huge string.
const (
	minPasswordLen = 8
	maxPasswordLen = 128
)

// uniqueViolation is the Postgres error code for breaking a unique index.
const uniqueViolation = "23505"

// normalizeEmail checks an email address and returns it trimmed and in lowercase, the form that is
// stored and compared.
func normalizeEmail(email string) (string, error) {
	trimmed := strings.TrimSpace(email)

	address, err := mail.ParseAddress(trimmed)
	if err != nil || address.Address != trimmed {
		return "", ErrInvalidEmail
	}

	return strings.ToLower(trimmed), nil
}

// checkPassword checks the length of a new password.
func checkPassword(password string) error {
	length := utf8.RuneCountInString(password)

	if length < minPasswordLen {
		return ErrPasswordTooShort
	}

	if length > maxPasswordLen {
		return ErrPasswordTooLong
	}

	return nil
}

// SignUp creates a user with a password sign-in method and a personal workspace, all in one
// transaction, so a failure leaves nothing half made. The workspace takes the given time zone, or
// UTC when it is empty. It returns ErrEmailTaken when the email is already in use.
func (s *Service) SignUp(ctx context.Context, email, password, displayName, timeZone string) (User, error) {
	normalized, err := normalizeEmail(email)
	if err != nil {
		return User{}, err
	}

	err = checkPassword(password)
	if err != nil {
		return User{}, err
	}

	zone, err := workspaces.ValidateTimeZone(timeZone)
	if err != nil {
		return User{}, fmt.Errorf("%w: %w", ErrInvalidTimeZone, err)
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return User{}, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return User{}, fmt.Errorf("begin sign-up: %w", err)
	}

	// Rolling back after a commit is a no-op, so this only cleans up when an error returns early.
	defer func() { _ = tx.Rollback(ctx) }()

	user := User{Email: normalized, DisplayName: strings.TrimSpace(displayName)}

	err = tx.QueryRow(ctx,
		`INSERT INTO users (email, display_name) VALUES ($1, $2) RETURNING id`,
		user.Email, user.DisplayName,
	).Scan(&user.ID)
	if err != nil {
		return User{}, signUpError(err, "insert the user")
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO identities (user_id, provider, subject, email, password_hash)
		VALUES ($1, 'password', $2, $2, $3)`,
		user.ID, user.Email, hash,
	)
	if err != nil {
		return User{}, signUpError(err, "insert the password identity")
	}

	_, err = workspaces.CreatePersonal(ctx, tx, user.ID, zone)
	if err != nil {
		return User{}, err
	}

	err = tx.Commit(ctx)
	if err != nil {
		return User{}, fmt.Errorf("commit sign-up: %w", err)
	}

	return user, nil
}

// signUpError turns a unique-index violation into ErrEmailTaken and wraps any other error with
// the step that failed.
func signUpError(err error, step string) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
		return ErrEmailTaken
	}

	return fmt.Errorf("%s: %w", step, err)
}
