package accounts

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/chetansinghsajwan/odyssey/backend/internal/auth"
)

// sessionLifetime is how long a session stays valid after it starts.
const sessionLifetime = 30 * 24 * time.Hour

// StartSession signs a user in on one device and returns the session token. The token is shown
// once: only its hash is stored.
func (s *Service) StartSession(ctx context.Context, userID uuid.UUID, userAgent string) (string, error) {
	token, err := auth.NewSessionToken()
	if err != nil {
		return "", err
	}

	_, err = s.pool.Exec(ctx,
		`INSERT INTO sessions (user_id, token_hash, expires_at, user_agent)
		VALUES ($1, $2, now() + make_interval(secs => $3), $4)`,
		userID, auth.HashSessionToken(token), sessionLifetime.Seconds(), userAgent,
	)
	if err != nil {
		return "", fmt.Errorf("insert the session: %w", err)
	}

	return token, nil
}

// Authenticate returns the user a session token belongs to and notes that the session was used.
// It returns ErrInvalidSession when the token is unknown, expired or signed out.
func (s *Service) Authenticate(ctx context.Context, token string) (User, error) {
	var user User

	err := s.pool.QueryRow(ctx,
		`WITH touched AS (
			UPDATE sessions SET last_used_at = now()
			WHERE token_hash = $1 AND deleted_at IS NULL AND expires_at > now()
			RETURNING user_id
		)
		SELECT u.id, u.email, u.display_name
		FROM touched
		INNER JOIN users AS u ON u.id = touched.user_id
		WHERE u.deleted_at IS NULL`,
		auth.HashSessionToken(token),
	).Scan(&user.ID, &user.Email, &user.DisplayName)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrInvalidSession
	}

	if err != nil {
		return User{}, fmt.Errorf("find the session: %w", err)
	}

	return user, nil
}

// SignOut ends the session a token belongs to. Signing out with an unknown or already ended
// token is not an error, because the result is the same: the token no longer works.
func (s *Service) SignOut(ctx context.Context, token string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE sessions SET deleted_at = now() WHERE token_hash = $1 AND deleted_at IS NULL`,
		auth.HashSessionToken(token),
	)
	if err != nil {
		return fmt.Errorf("end the session: %w", err)
	}

	return nil
}
