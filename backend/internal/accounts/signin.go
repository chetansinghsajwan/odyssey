package accounts

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/jackc/pgx/v5"

	"github.com/chetansinghsajwan/odyssey/backend/internal/auth"
)

// dummyPasswordHash is a valid hash of a password nobody has. Signing in with an unknown email
// verifies against it, so that case takes as long as a wrong password and the response time does
// not reveal which emails have accounts. It is made on first use, and a failed attempt, such as
// auth.ErrBusy, is not kept, so the next call tries again.
var dummyHash struct {
	mu    sync.Mutex
	value string
}

// dummyPasswordHash returns the dummy hash, making it when it does not exist yet.
func dummyPasswordHash() (string, error) {
	dummyHash.mu.Lock()
	defer dummyHash.mu.Unlock()

	if dummyHash.value == "" {
		hash, err := auth.HashPassword("a password that no account has")
		if err != nil {
			return "", err
		}

		dummyHash.value = hash
	}

	return dummyHash.value, nil
}

// SignIn checks an email and a password and returns the user. It returns ErrInvalidCredentials
// for an unknown email and for a wrong password, without saying which.
func (s *Service) SignIn(ctx context.Context, email, password string) (User, error) {
	normalized, err := normalizeEmail(email)
	if err != nil {
		// A malformed email cannot have an account, so it fails like a wrong one, after the same
		// hashing work.
		return User{}, s.rejectUnknown(password)
	}

	var (
		user User
		hash string
	)

	err = s.pool.QueryRow(ctx,
		`SELECT u.id, u.email, u.display_name, i.password_hash
		FROM identities AS i
		INNER JOIN users AS u ON u.id = i.user_id
		WHERE i.provider = 'password' AND i.subject = $1
			AND i.deleted_at IS NULL AND u.deleted_at IS NULL`,
		normalized,
	).Scan(&user.ID, &user.Email, &user.DisplayName, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, s.rejectUnknown(password)
	}

	if err != nil {
		return User{}, fmt.Errorf("find the password identity: %w", err)
	}

	ok, err := auth.VerifyPassword(password, hash)
	if err != nil {
		return User{}, fmt.Errorf("verify the password of user %s: %w", user.ID, err)
	}

	if !ok {
		return User{}, ErrInvalidCredentials
	}

	return user, nil
}

// rejectUnknown does the password hashing work for an account that does not exist and returns
// ErrInvalidCredentials, or the error that stopped it.
func (s *Service) rejectUnknown(password string) error {
	hash, err := dummyPasswordHash()
	if err != nil {
		return fmt.Errorf("make the dummy password hash: %w", err)
	}

	// The result is ignored on purpose: the dummy hash never matches, and only the time matters.
	_, err = auth.VerifyPassword(password, hash)
	if err != nil {
		return fmt.Errorf("verify against the dummy hash: %w", err)
	}

	return ErrInvalidCredentials
}
