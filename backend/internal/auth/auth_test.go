package auth_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/chetansinghsajwan/odyssey/backend/internal/auth"
)

// TestPasswordRoundTrip checks that a hashed password verifies with the same password and fails
// with a different one.
func TestPasswordRoundTrip(t *testing.T) {
	hash, err := auth.HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}

	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatalf("hash = %q, want an argon2id PHC string", hash)
	}

	ok, err := auth.VerifyPassword("correct horse battery staple", hash)
	if err != nil || !ok {
		t.Fatalf("VerifyPassword(right) = %v, %v, want true, nil", ok, err)
	}

	ok, err = auth.VerifyPassword("wrong password", hash)
	if err != nil || ok {
		t.Fatalf("VerifyPassword(wrong) = %v, %v, want false, nil", ok, err)
	}
}

// TestPasswordHashesDiffer checks that the same password gets a different hash each time, which
// shows the salt is random.
func TestPasswordHashesDiffer(t *testing.T) {
	first, err := auth.HashPassword("same password")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}

	second, err := auth.HashPassword("same password")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}

	if first == second {
		t.Fatal("two hashes of one password are equal, want different salts")
	}
}

// TestVerifyRejectsMalformedHash checks that a bad stored hash is an error and not a wrong password.
func TestVerifyRejectsMalformedHash(t *testing.T) {
	for _, hash := range []string{"", "plain", "$bcrypt$x$y$z$w", "$argon2id$v=19$m=x$salt$key"} {
		ok, err := auth.VerifyPassword("anything", hash)
		if err == nil || ok {
			t.Errorf("VerifyPassword(%q) = %v, %v, want false and an error", hash, ok, err)
		}
	}
}

// TestSessionTokens checks that tokens are unique and that the hash is stable and 32 bytes.
func TestSessionTokens(t *testing.T) {
	first, err := auth.NewSessionToken()
	if err != nil {
		t.Fatalf("NewSessionToken: %v", err)
	}

	second, err := auth.NewSessionToken()
	if err != nil {
		t.Fatalf("NewSessionToken: %v", err)
	}

	if first == second {
		t.Fatal("two tokens are equal, want random tokens")
	}

	hash := auth.HashSessionToken(first)
	if len(hash) != 32 {
		t.Fatalf("hash length = %d, want 32", len(hash))
	}

	if !bytes.Equal(hash, auth.HashSessionToken(first)) {
		t.Fatal("hashing the same token twice gave different hashes")
	}

	if bytes.Equal(hash, auth.HashSessionToken(second)) {
		t.Fatal("different tokens gave the same hash")
	}
}
