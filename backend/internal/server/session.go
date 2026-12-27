package server

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strings"

	"github.com/chetansinghsajwan/odyssey/backend/internal/accounts"
	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
)

// errUnauthorized is returned by the session middleware when a request needs a session and does
// not have a valid one. writeError turns it into a 401 response.
var errUnauthorized = errors.New("the request is not signed in")

// publicOperations are the operations that work without a session, named as the generated code
// names them (the Go method names). Every other operation requires a session, so a new route is
// protected until it is listed here on purpose.
var publicOperations = map[string]bool{
	"GetHealth": true,
	"GetReady":  true,
	"SignUp":    true,
	"SignIn":    true,

	"StartSocialSignIn":    true,
	"FinishSocialSignIn":   true,
	"ExchangeSocialSignIn": true,
}

// requireSession is the strict-handler middleware that checks the bearer token of every operation
// that is not public, and puts the user in the request context for the handler.
func (s Server) requireSession(next api.StrictHandlerFunc, operationID string) api.StrictHandlerFunc {
	return func(ctx context.Context, w http.ResponseWriter, r *http.Request, request any) (any, error) {
		ctx = context.WithValue(ctx, userAgentKey, r.UserAgent())
		ctx = context.WithValue(ctx, clientAddressKey, requestAddress(r, s.TrustedProxy))

		if publicOperations[operationID] {
			return next(ctx, w, r, request)
		}

		token, ok := bearerToken(r)
		if !ok {
			return nil, errUnauthorized
		}

		user, err := s.Accounts.Authenticate(ctx, token)
		if errors.Is(err, accounts.ErrInvalidSession) {
			return nil, errUnauthorized
		}

		if err != nil {
			return nil, err
		}

		ctx = context.WithValue(ctx, userKey, user)
		ctx = context.WithValue(ctx, tokenKey, token)

		return next(ctx, w, r, request)
	}
}

// bearerToken returns the token from an "Authorization: Bearer <token>" header. It reports false
// when the header is missing or has another scheme.
func bearerToken(r *http.Request) (string, bool) {
	scheme, token, found := strings.Cut(r.Header.Get("Authorization"), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") || token == "" {
		return "", false
	}

	return token, true
}

// requestAddress returns the address a request came from. Behind a trusted proxy it is the
// left-most entry of X-Forwarded-For, and otherwise the address of the connection.
//
// shortcut: an IPv6 client is counted by its full address, not its /64 network, so a client with
// a whole network can rotate addresses past the limit. Group by prefix when that matters.
func requestAddress(r *http.Request, trustedProxy bool) string {
	if trustedProxy {
		first, _, _ := strings.Cut(r.Header.Get("X-Forwarded-For"), ",")

		first = strings.TrimSpace(first)
		if first != "" {
			return first
		}
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}

	return host
}
