package accounts_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/chetansinghsajwan/odyssey/backend/internal/accounts"
	"github.com/chetansinghsajwan/odyssey/backend/internal/testdb"
)

// newService returns a Service on the test database and a fresh email no other test uses.
func newService(t *testing.T) (*accounts.Service, string) {
	t.Helper()

	return accounts.New(testdb.Open(t)), uuid.NewString() + "@example.com"
}

// TestSignUpThenSignIn checks that a new account can sign in, and that the email is stored in
// lowercase and found whatever its case.
func TestSignUpThenSignIn(t *testing.T) {
	service, email := newService(t)
	ctx := context.Background()

	user, err := service.SignUp(ctx, "  "+email+"  ", "a long enough password", " Ada ", "")
	if err != nil {
		t.Fatalf("SignUp: %v", err)
	}

	if user.Email != email || user.DisplayName != "Ada" {
		t.Fatalf("user = %+v, want email %q and name Ada", user, email)
	}

	got, err := service.SignIn(ctx, upper(email), "a long enough password")
	if err != nil {
		t.Fatalf("SignIn: %v", err)
	}

	if got.ID != user.ID {
		t.Fatalf("SignIn user = %s, want %s", got.ID, user.ID)
	}
}

// upper returns the text in capital letters, to test that emails match without case.
func upper(text string) string {
	result := []rune(text)
	for i, r := range result {
		if r >= 'a' && r <= 'z' {
			result[i] = r - 'a' + 'A'
		}
	}

	return string(result)
}

// TestSignUpRejectsBadInput checks the validation errors for the email and the password.
func TestSignUpRejectsBadInput(t *testing.T) {
	service, email := newService(t)
	ctx := context.Background()

	cases := []struct {
		name     string
		email    string
		password string
		want     error
	}{
		{"not an email", "nope", "a long enough password", accounts.ErrInvalidEmail},
		{"name in the address", "Ada <" + email + ">", "a long enough password", accounts.ErrInvalidEmail},
		{"short password", email, "short", accounts.ErrPasswordTooShort},
	}

	for _, c := range cases {
		_, err := service.SignUp(ctx, c.email, c.password, "Ada", "")
		if !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v, want %v", c.name, err, c.want)
		}
	}
}

// TestSignUpRejectsADuplicateEmail checks that a second sign-up with the same email fails, even
// with a different case.
func TestSignUpRejectsADuplicateEmail(t *testing.T) {
	service, email := newService(t)
	ctx := context.Background()

	_, err := service.SignUp(ctx, email, "a long enough password", "Ada", "")
	if err != nil {
		t.Fatalf("SignUp: %v", err)
	}

	_, err = service.SignUp(ctx, upper(email), "another long password", "Ada Two", "")
	if !errors.Is(err, accounts.ErrEmailTaken) {
		t.Fatalf("second SignUp err = %v, want %v", err, accounts.ErrEmailTaken)
	}
}

// TestSignInRejectsWrongCredentials checks that a wrong password and an unknown email both give
// the same error.
func TestSignInRejectsWrongCredentials(t *testing.T) {
	service, email := newService(t)
	ctx := context.Background()

	_, err := service.SignUp(ctx, email, "a long enough password", "Ada", "")
	if err != nil {
		t.Fatalf("SignUp: %v", err)
	}

	_, err = service.SignIn(ctx, email, "the wrong password")
	if !errors.Is(err, accounts.ErrInvalidCredentials) {
		t.Errorf("wrong password err = %v, want %v", err, accounts.ErrInvalidCredentials)
	}

	_, err = service.SignIn(ctx, uuid.NewString()+"@example.com", "a long enough password")
	if !errors.Is(err, accounts.ErrInvalidCredentials) {
		t.Errorf("unknown email err = %v, want %v", err, accounts.ErrInvalidCredentials)
	}

	_, err = service.SignIn(ctx, "not an email", "a long enough password")
	if !errors.Is(err, accounts.ErrInvalidCredentials) {
		t.Errorf("malformed email err = %v, want %v", err, accounts.ErrInvalidCredentials)
	}
}

// TestSessionLifecycle checks that a session token identifies the user until the user signs out,
// and that an unknown token is rejected.
func TestSessionLifecycle(t *testing.T) {
	service, email := newService(t)
	ctx := context.Background()

	user, err := service.SignUp(ctx, email, "a long enough password", "Ada", "")
	if err != nil {
		t.Fatalf("SignUp: %v", err)
	}

	token, err := service.StartSession(ctx, user.ID, "test")
	if err != nil {
		t.Fatalf("StartSession: %v", err)
	}

	got, err := service.Authenticate(ctx, token)
	if err != nil || got.ID != user.ID {
		t.Fatalf("Authenticate = %+v, %v, want user %s", got, err, user.ID)
	}

	_, err = service.Authenticate(ctx, "not a real token")
	if !errors.Is(err, accounts.ErrInvalidSession) {
		t.Errorf("unknown token err = %v, want %v", err, accounts.ErrInvalidSession)
	}

	err = service.SignOut(ctx, token)
	if err != nil {
		t.Fatalf("SignOut: %v", err)
	}

	_, err = service.Authenticate(ctx, token)
	if !errors.Is(err, accounts.ErrInvalidSession) {
		t.Errorf("signed-out token err = %v, want %v", err, accounts.ErrInvalidSession)
	}
}

// newSessionFixture signs up a user and starts a session, and returns the service, the pool for
// direct checks and edits, the user and the token.
func newSessionFixture(t *testing.T, userAgent string) (*accounts.Service, *pgxpool.Pool, accounts.User, string) {
	t.Helper()

	pool := testdb.Open(t)
	service := accounts.New(pool)
	ctx := context.Background()

	user, err := service.SignUp(ctx, uuid.NewString()+"@example.com", "a long enough password", "Ada", "")
	if err != nil {
		t.Fatalf("SignUp: %v", err)
	}

	token, err := service.StartSession(ctx, user.ID, userAgent)
	if err != nil {
		t.Fatalf("StartSession: %v", err)
	}

	return service, pool, user, token
}

// TestAuthenticateRejectsAnExpiredSession checks that a session past its expiry no longer works.
func TestAuthenticateRejectsAnExpiredSession(t *testing.T) {
	service, pool, user, token := newSessionFixture(t, "test")
	ctx := context.Background()

	_, err := pool.Exec(ctx, `UPDATE sessions SET expires_at = now() - interval '1 minute' WHERE user_id = $1`, user.ID)
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.Authenticate(ctx, token)
	if !errors.Is(err, accounts.ErrInvalidSession) {
		t.Fatalf("expired session err = %v, want %v", err, accounts.ErrInvalidSession)
	}
}

// TestAuthenticateRejectsADeletedUser checks that the session of a soft-deleted user is invalid.
func TestAuthenticateRejectsADeletedUser(t *testing.T) {
	service, pool, user, token := newSessionFixture(t, "test")
	ctx := context.Background()

	_, err := pool.Exec(ctx, `UPDATE users SET deleted_at = now() WHERE id = $1`, user.ID)
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.Authenticate(ctx, token)
	if !errors.Is(err, accounts.ErrInvalidSession) {
		t.Fatalf("deleted user err = %v, want %v", err, accounts.ErrInvalidSession)
	}
}

// TestAuthenticateTouchesOnlyAnOldSession checks that last_used_at moves when it is older than
// five minutes and stays when it is recent, and that the session works either way.
func TestAuthenticateTouchesOnlyAnOldSession(t *testing.T) {
	service, pool, user, token := newSessionFixture(t, "test")
	ctx := context.Background()

	lastUsed := func() time.Time {
		var at time.Time

		err := pool.QueryRow(ctx, `SELECT last_used_at FROM sessions WHERE user_id = $1`, user.ID).Scan(&at)
		if err != nil {
			t.Fatal(err)
		}

		return at
	}

	recent := lastUsed()

	got, err := service.Authenticate(ctx, token)
	if err != nil || got.ID != user.ID {
		t.Fatalf("Authenticate = %+v, %v, want user %s", got, err, user.ID)
	}

	if !lastUsed().Equal(recent) {
		t.Error("a recent session had its last_used_at updated")
	}

	_, err = pool.Exec(ctx, `UPDATE sessions SET last_used_at = now() - interval '10 minutes' WHERE user_id = $1`, user.ID)
	if err != nil {
		t.Fatal(err)
	}

	old := lastUsed()

	got, err = service.Authenticate(ctx, token)
	if err != nil || got.ID != user.ID {
		t.Fatalf("Authenticate of an old session = %+v, %v, want user %s", got, err, user.ID)
	}

	if !lastUsed().After(old) {
		t.Error("an old session did not have its last_used_at updated")
	}
}

// TestStartSessionTruncatesTheUserAgent checks that a long User-Agent is cut to 256 characters.
func TestStartSessionTruncatesTheUserAgent(t *testing.T) {
	_, pool, user, _ := newSessionFixture(t, strings.Repeat("\u00e9", 1000))

	var length int

	err := pool.QueryRow(context.Background(),
		`SELECT char_length(user_agent) FROM sessions WHERE user_id = $1`, user.ID,
	).Scan(&length)
	if err != nil || length != 256 {
		t.Fatalf("stored user agent length = %d, %v, want 256", length, err)
	}
}

// TestPurgeSessions checks that sessions expired or signed out over a week ago are deleted and
// the others stay.
func TestPurgeSessions(t *testing.T) {
	service, pool, user, token := newSessionFixture(t, "test")
	ctx := context.Background()

	_, err := service.StartSession(ctx, user.ID, "expired")
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.StartSession(ctx, user.ID, "signed out")
	if err != nil {
		t.Fatal(err)
	}

	_, err = pool.Exec(ctx, `UPDATE sessions SET expires_at = now() - interval '8 days' WHERE user_agent = 'expired' AND user_id = $1`, user.ID)
	if err != nil {
		t.Fatal(err)
	}

	_, err = pool.Exec(ctx, `UPDATE sessions SET deleted_at = now() - interval '8 days' WHERE user_agent = 'signed out' AND user_id = $1`, user.ID)
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.PurgeSessions(ctx)
	if err != nil {
		t.Fatalf("PurgeSessions: %v", err)
	}

	var count int

	err = pool.QueryRow(ctx, `SELECT count(*) FROM sessions WHERE user_id = $1`, user.ID).Scan(&count)
	if err != nil || count != 1 {
		t.Fatalf("sessions left = %d, %v, want 1", count, err)
	}

	_, err = service.Authenticate(ctx, token)
	if err != nil {
		t.Errorf("the live session was purged: %v", err)
	}
}
