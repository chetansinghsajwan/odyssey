package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
)

// sessionTokenBytes is the size of a session token before encoding: 256 bits from the system
// random source, which cannot be guessed.
const sessionTokenBytes = 32

// NewSessionToken makes a random session token. The client keeps the token, and the database
// keeps only its hash, so a leaked database cannot be used to sign in.
func NewSessionToken() (string, error) {
	raw := make([]byte, sessionTokenBytes)

	_, err := rand.Read(raw)
	if err != nil {
		return "", fmt.Errorf("make a session token: %w", err)
	}

	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// HashSessionToken returns the SHA-256 hash of a session token, which is what the sessions table
// stores. A fast hash is enough because the token is random and long, unlike a password.
func HashSessionToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))

	return sum[:]
}

// PKCEChallenge returns the S256 code challenge of a PKCE verifier: the unpadded base64url of its
// SHA-256 hash.
func PKCEChallenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))

	return base64.RawURLEncoding.EncodeToString(sum[:])
}
