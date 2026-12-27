package accounts

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/chetansinghsajwan/odyssey/backend/internal/auth"
)

// ErrInvalidFlow means a social sign-in state or code is unknown, expired, already used, or does
// not match its PKCE verifier.
var ErrInvalidFlow = errors.New("the sign-in is not valid or has expired")

// The lifetimes of a social sign-in: the time the person has to sign in at the provider, and the
// time the client has to exchange its code after that.
const (
	flowLifetime = 10 * time.Minute
	codeLifetime = 2 * time.Minute
)

// Flow is a social sign-in in progress.
type Flow struct {
	// State is the random value that ties the provider's callback to this flow.
	State string

	// Provider is the sign_in_provider value, such as "google".
	Provider string

	// ProviderVerifier is the PKCE verifier of this server's request to the provider.
	ProviderVerifier string

	// Nonce is the value the provider must put in the ID token.
	Nonce string

	// RedirectURI is where the client waits for the result.
	RedirectURI string

	// ClientChallenge is the S256 PKCE challenge of the client's own verifier.
	ClientChallenge string

	// TimeZone is the IANA time zone for the workspace of a new user, or empty.
	TimeZone string
}

// StartFlow stores a new flow.
func (s *Service) StartFlow(ctx context.Context, flow Flow) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO oauth_flows
			(state_hash, provider, provider_verifier, nonce, redirect_uri, client_challenge, time_zone, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, now() + make_interval(secs => $8))`,
		auth.HashSessionToken(flow.State), flow.Provider, flow.ProviderVerifier, flow.Nonce,
		flow.RedirectURI, flow.ClientChallenge, flow.TimeZone, flowLifetime.Seconds(),
	)
	if err != nil {
		return fmt.Errorf("insert the sign-in flow: %w", err)
	}

	return nil
}

// ClaimFlow marks the flow of a state as used and returns it, so a callback cannot run twice. It
// returns ErrInvalidFlow when the state is unknown, expired or already claimed.
func (s *Service) ClaimFlow(ctx context.Context, state string) (Flow, error) {
	flow := Flow{State: state}

	err := s.pool.QueryRow(ctx,
		`UPDATE oauth_flows SET claimed_at = now()
		WHERE state_hash = $1 AND claimed_at IS NULL AND expires_at > now()
		RETURNING provider, provider_verifier, nonce, redirect_uri, client_challenge, time_zone`,
		auth.HashSessionToken(state),
	).Scan(&flow.Provider, &flow.ProviderVerifier, &flow.Nonce, &flow.RedirectURI, &flow.ClientChallenge, &flow.TimeZone)
	if errors.Is(err, pgx.ErrNoRows) {
		return Flow{}, ErrInvalidFlow
	}

	if err != nil {
		return Flow{}, fmt.Errorf("claim the sign-in flow: %w", err)
	}

	return flow, nil
}

// FinishFlow records the user a claimed flow signed in and returns the one-time code the client
// exchanges for a session.
func (s *Service) FinishFlow(ctx context.Context, state string, userID uuid.UUID) (string, error) {
	code, err := auth.NewSessionToken()
	if err != nil {
		return "", err
	}

	tag, err := s.pool.Exec(ctx,
		`UPDATE oauth_flows
		SET exchange_hash = $2, user_id = $3, expires_at = now() + make_interval(secs => $4)
		WHERE state_hash = $1 AND claimed_at IS NOT NULL AND exchange_hash IS NULL`,
		auth.HashSessionToken(state), auth.HashSessionToken(code), userID, codeLifetime.Seconds(),
	)
	if err != nil {
		return "", fmt.Errorf("finish the sign-in flow: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return "", ErrInvalidFlow
	}

	return code, nil
}

// ExchangeFlow trades a one-time code and the client's PKCE verifier for the signed-in user. The
// code is deleted on the first try, so a wrong verifier burns it.
func (s *Service) ExchangeFlow(ctx context.Context, code, clientVerifier string) (User, error) {
	var (
		user      User
		challenge string
	)

	err := s.pool.QueryRow(ctx,
		`WITH used AS (
			DELETE FROM oauth_flows WHERE exchange_hash = $1 AND expires_at > now()
			RETURNING user_id, client_challenge
		)
		SELECT u.id, u.email, u.display_name, used.client_challenge
		FROM used INNER JOIN users AS u ON u.id = used.user_id AND u.deleted_at IS NULL`,
		auth.HashSessionToken(code),
	).Scan(&user.ID, &user.Email, &user.DisplayName, &challenge)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrInvalidFlow
	}

	if err != nil {
		return User{}, fmt.Errorf("exchange the sign-in code: %w", err)
	}

	if subtle.ConstantTimeCompare([]byte(auth.PKCEChallenge(clientVerifier)), []byte(challenge)) != 1 {
		return User{}, ErrInvalidFlow
	}

	return user, nil
}

// PurgeFlows deletes the flows that expired and returns how many it deleted.
func (s *Service) PurgeFlows(ctx context.Context) (int64, error) {
	tag, err := s.pool.Exec(ctx, `DELETE FROM oauth_flows WHERE expires_at < now()`)
	if err != nil {
		return 0, fmt.Errorf("purge the expired sign-in flows: %w", err)
	}

	return tag.RowsAffected(), nil
}
