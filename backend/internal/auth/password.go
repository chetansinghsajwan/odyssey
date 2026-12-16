// Package auth holds the password hashing and session token helpers. It has no database or HTTP
// code, so it is easy to test.
package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// The argon2id cost settings. They follow the OWASP minimum for argon2id (19 MiB of memory,
// 2 passes, 1 lane), which suits a small Cloud Run instance. Raise them when the instance grows.
const (
	argonMemoryKiB = 19 * 1024
	argonPasses    = 2
	argonLanes     = 1
	argonKeyLen    = 32
	argonSaltLen   = 16
)

// MaxConcurrentHashes is how many argon2 computations run at once. Each one holds about 19 MiB
// and a CPU, so more than a few at a time would starve the instance of memory.
const MaxConcurrentHashes = 4

// ErrBusy means every hashing slot is taken, so the caller should try again in a moment.
var ErrBusy = errors.New("the server is busy hashing passwords")

// hashSlots holds one token for each argon2 computation that runs now.
var hashSlots = make(chan struct{}, MaxConcurrentHashes)

// acquireHashSlot takes a hashing slot without waiting. It reports false when none is free, and
// the caller must call releaseHashSlot after a true.
func acquireHashSlot() bool {
	select {
	case hashSlots <- struct{}{}:
		return true
	default:
		return false
	}
}

// releaseHashSlot frees a slot taken by acquireHashSlot.
func releaseHashSlot() {
	<-hashSlots
}

// HashPassword hashes a password with argon2id and a random salt. The result is a self-describing
// PHC string, so the cost settings can change later and old hashes still verify. It returns
// ErrBusy when too many hashes are running already.
func HashPassword(password string) (string, error) {
	if !acquireHashSlot() {
		return "", ErrBusy
	}

	defer releaseHashSlot()

	salt := make([]byte, argonSaltLen)

	_, err := rand.Read(salt)
	if err != nil {
		return "", fmt.Errorf("make a salt: %w", err)
	}

	key := argon2.IDKey([]byte(password), salt, argonPasses, argonMemoryKiB, argonLanes, argonKeyLen)

	return fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		argonMemoryKiB,
		argonPasses,
		argonLanes,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	), nil
}

// VerifyPassword reports whether the password matches a hash made by HashPassword. It returns an
// error when the hash is malformed, which means the stored data is bad and not that the password
// is wrong. It returns ErrBusy when too many hashes are running already.
func VerifyPassword(password, encodedHash string) (bool, error) {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, fmt.Errorf("password hash is not an argon2id PHC string")
	}

	var version int

	_, err := fmt.Sscanf(parts[2], "v=%d", &version)
	if err != nil || version != argon2.Version {
		return false, fmt.Errorf("password hash has an unsupported argon2 version %q", parts[2])
	}

	var memoryKiB, passes uint32

	var lanes uint8

	_, err = fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memoryKiB, &passes, &lanes)
	if err != nil {
		return false, fmt.Errorf("password hash has bad cost settings %q: %w", parts[3], err)
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, fmt.Errorf("password hash has a bad salt: %w", err)
	}

	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, fmt.Errorf("password hash has a bad key: %w", err)
	}

	if !acquireHashSlot() {
		return false, ErrBusy
	}

	defer releaseHashSlot()

	got := argon2.IDKey([]byte(password), salt, passes, memoryKiB, lanes, uint32(len(want)))

	return subtle.ConstantTimeCompare(got, want) == 1, nil
}
