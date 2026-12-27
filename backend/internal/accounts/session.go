package accounts

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/chetansinghsajwan/odyssey/backend/internal/auth"
)

// sessionLifetime is how long a session stays valid after it starts.
const sessionLifetime = 30 * 24 * time.Hour

// maxUserAgentLen is the longest User-Agent kept with a session, in characters. A client can send
// any header, so the stored text has a limit.
const maxUserAgentLen = 256

// lastUsedGranularity is how old last_used_at must be before a request updates it, so a busy
// client does not write to its session row on every request.
const lastUsedGranularity = 5 * time.Minute

// purgeAfter is how long an expired or signed-out session stays in the table before it is deleted.
const purgeAfter = 7 * 24 * time.Hour

// purgeEvery is the time between two purges of old sessions.
const purgeEvery = 24 * time.Hour

// truncateUserAgent cuts a User-Agent to maxUserAgentLen characters and drops bytes that are not
// valid UTF-8, which Postgres would refuse.
func truncateUserAgent(userAgent string) string {
	userAgent = strings.ToValidUTF8(userAgent, "")
	if utf8.RuneCountInString(userAgent) <= maxUserAgentLen {
		return userAgent
	}

	return string([]rune(userAgent)[:maxUserAgentLen])
}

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
		userID, auth.HashSessionToken(token), sessionLifetime.Seconds(), truncateUserAgent(userAgent),
	)
	if err != nil {
		return "", fmt.Errorf("insert the session: %w", err)
	}

	return token, nil
}

// Authenticate returns the user a session token belongs to and notes that the session was used,
// at most once every five minutes. It returns ErrInvalidSession when the token is unknown, expired or signed out.
func (s *Service) Authenticate(ctx context.Context, token string) (User, error) {
	var user User

	err := s.pool.QueryRow(ctx,
		`WITH live AS (
			SELECT id, user_id FROM sessions
			WHERE token_hash = $1 AND deleted_at IS NULL AND expires_at > now()
		), touched AS (
			UPDATE sessions SET last_used_at = now()
			WHERE id IN (SELECT id FROM live) AND last_used_at < now() - make_interval(secs => $2)
		)
		SELECT u.id, u.email, u.display_name
		FROM live
		INNER JOIN users AS u ON u.id = live.user_id
		WHERE u.deleted_at IS NULL`,
		auth.HashSessionToken(token), lastUsedGranularity.Seconds(),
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

// PurgeSessions deletes the sessions that expired or were signed out more than a week ago and
// returns how many it deleted.
func (s *Service) PurgeSessions(ctx context.Context) (int64, error) {
	tag, err := s.pool.Exec(ctx,
		`DELETE FROM sessions
		WHERE expires_at < now() - make_interval(secs => $1)
			OR deleted_at < now() - make_interval(secs => $1)`,
		purgeAfter.Seconds(),
	)
	if err != nil {
		return 0, fmt.Errorf("purge the old sessions: %w", err)
	}

	return tag.RowsAffected(), nil
}

// RunSessionPurge purges old sessions and expired sign-in flows now and then once a day, until the context ends. A failure
// is logged and the next day tries again.
func (s *Service) RunSessionPurge(ctx context.Context) {
	ticker := time.NewTicker(purgeEvery)
	defer ticker.Stop()

	for {
		count, err := s.PurgeSessions(ctx)
		if err != nil {
			slog.Error("purge the old sessions", "error", err)
		} else {
			slog.Info("purged the old sessions", "count", count)
		}

		count, err = s.PurgeFlows(ctx)
		if err != nil {
			slog.Error("purge the expired sign-in flows", "error", err)
		} else {
			slog.Info("purged the expired sign-in flows", "count", count)
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
