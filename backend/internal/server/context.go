package server

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/accounts"
)

// contextKey is the type of the keys this package stores in a request context, so they cannot
// clash with keys from other packages.
type contextKey int

// The values the session middleware puts in a request context.
const (
	// userKey holds the signed-in accounts.User.
	userKey contextKey = iota

	// tokenKey holds the session token the request came with.
	tokenKey

	// userAgentKey holds the request's User-Agent header.
	userAgentKey

	// clientAddressKey holds the address the request came from, for rate limiting.
	clientAddressKey

	// requestIDKey holds the ID the request log gave the request.
	requestIDKey
)

// requestID returns the ID of a request, which the request log also writes and sends back in the
// X-Request-Id header. It is empty when the request did not pass through the log.
func requestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey).(string)

	return id
}

// currentUser returns the signed-in user of a request. It reports false on a public route, where
// nobody is signed in.
func currentUser(ctx context.Context) (accounts.User, bool) {
	user, ok := ctx.Value(userKey).(accounts.User)

	return user, ok
}

// currentUserID returns the ID of the signed-in user for a handler that needs a session. Having
// none is a mistake in the code, so it is an error and not a failed request; the name is the
// operation, for the message.
func currentUserID(ctx context.Context, operation string) (uuid.UUID, error) {
	user, ok := currentUser(ctx)
	if !ok {
		return uuid.Nil, errors.New(operation + " ran without a user in the context")
	}

	return user.ID, nil
}

// currentToken returns the session token the request came with. It reports false on a public
// route.
func currentToken(ctx context.Context) (string, bool) {
	token, ok := ctx.Value(tokenKey).(string)

	return token, ok
}

// userAgent returns the request's User-Agent header, which names the device a session starts on.
func userAgent(ctx context.Context) string {
	value, _ := ctx.Value(userAgentKey).(string)

	return value
}

// clientAddress returns the address the request came from, which keys the rate limits.
func clientAddress(ctx context.Context) string {
	value, _ := ctx.Value(clientAddressKey).(string)

	return value
}
