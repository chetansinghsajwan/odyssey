package accounts_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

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
