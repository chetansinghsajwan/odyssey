package accounts

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/chetansinghsajwan/odyssey/backend/internal/workspaces"
)

// SocialProfile is what a sign-in provider says about a user.
type SocialProfile struct {
	// Provider is the sign_in_provider value, such as "google".
	Provider string

	// Subject is the provider's stable ID of the user.
	Subject string

	// Email is the user's email at the provider.
	Email string

	// EmailVerified is true when the provider checked that the user owns Email.
	EmailVerified bool

	// Name is the user's full name, or empty.
	Name string
}

// SignInWithProvider returns the user a provider profile belongs to, in one transaction:
//
//  1. a user who signed in with this provider before is returned;
//  2. a user with the same email gets the provider linked, only when the provider verified the
//     email (design.md section 5), and otherwise it fails with ErrEmailTaken;
//  3. otherwise a user, the provider identity and a personal workspace in timeZone are created.
func (s *Service) SignInWithProvider(ctx context.Context, profile SocialProfile, timeZone string) (User, error) {
	email, err := normalizeEmail(profile.Email)
	if err != nil {
		return User{}, err
	}

	zone, err := workspaces.ValidateTimeZone(timeZone)
	if err != nil {
		return User{}, fmt.Errorf("%w: %w", ErrInvalidTimeZone, err)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return User{}, fmt.Errorf("begin the %s sign-in: %w", profile.Provider, err)
	}

	defer func() { _ = tx.Rollback(ctx) }()

	user, err := signInWithProvider(ctx, tx, profile, email, zone)
	if err != nil {
		return User{}, err
	}

	err = tx.Commit(ctx)
	if err != nil {
		return User{}, fmt.Errorf("commit the %s sign-in: %w", profile.Provider, err)
	}

	return user, nil
}

// signInWithProvider is the body of SignInWithProvider, inside its transaction.
func signInWithProvider(ctx context.Context, tx pgx.Tx, profile SocialProfile, email, zone string) (User, error) {
	var user User

	err := tx.QueryRow(ctx,
		`SELECT u.id, u.email, u.display_name
		FROM identities AS i
		INNER JOIN users AS u ON u.id = i.user_id
		WHERE i.provider = $1 AND i.subject = $2 AND i.deleted_at IS NULL AND u.deleted_at IS NULL`,
		profile.Provider, profile.Subject,
	).Scan(&user.ID, &user.Email, &user.DisplayName)
	if err == nil {
		return user, nil
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		return User{}, fmt.Errorf("find the %s identity: %w", profile.Provider, err)
	}

	err = tx.QueryRow(ctx,
		`SELECT id, email, display_name FROM users WHERE lower(email) = $1 AND deleted_at IS NULL`,
		email,
	).Scan(&user.ID, &user.Email, &user.DisplayName)

	switch {
	case err == nil:
		if !profile.EmailVerified {
			return User{}, ErrEmailTaken
		}
	case errors.Is(err, pgx.ErrNoRows):
		user, err = insertSocialUser(ctx, tx, profile, email, zone)
		if err != nil {
			return User{}, err
		}
	default:
		return User{}, fmt.Errorf("find the user by email: %w", err)
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO identities (user_id, provider, subject, email, is_email_verified)
		VALUES ($1, $2, $3, $4, $5)`,
		user.ID, profile.Provider, profile.Subject, email, profile.EmailVerified,
	)
	if err != nil {
		return User{}, signUpError(err, "insert the "+profile.Provider+" identity")
	}

	return user, nil
}

// insertSocialUser creates a user and a personal workspace for a first-time provider sign-in. The
// identity is inserted by the caller.
func insertSocialUser(ctx context.Context, tx pgx.Tx, profile SocialProfile, email, zone string) (User, error) {
	name := strings.TrimSpace(profile.Name)
	if name == "" {
		name, _, _ = strings.Cut(email, "@")
	}

	user := User{Email: email, DisplayName: name}

	err := tx.QueryRow(ctx,
		`INSERT INTO users (email, display_name) VALUES ($1, $2) RETURNING id`,
		user.Email, user.DisplayName,
	).Scan(&user.ID)
	if err != nil {
		return User{}, signUpError(err, "insert the user")
	}

	_, err = workspaces.CreatePersonal(ctx, tx, user.ID, zone)
	if err != nil {
		return User{}, err
	}

	return user, nil
}
