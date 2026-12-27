package server

import (
	"context"
	"encoding/base64"
	"errors"
	"log/slog"
	"net/url"
	"slices"

	"github.com/chetansinghsajwan/odyssey/backend/internal/accounts"
	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/auth"
	"github.com/chetansinghsajwan/odyssey/backend/internal/oauth"
	"github.com/chetansinghsajwan/odyssey/backend/internal/workspaces"
)

// SocialSignIn is what the server needs to sign users in with providers such as Google. A server
// without providers leaves it zero, and every provider route answers 404.
type SocialSignIn struct {
	// Client calls the providers.
	Client *oauth.Client

	// Providers are the providers that are set up, by ID.
	Providers map[string]oauth.Provider

	// PublicBaseURL is the address the API is reachable at from outside, without a trailing slash.
	// The providers call back to it.
	PublicBaseURL string

	// RedirectURIs are the client addresses a sign-in may return to, matched exactly.
	RedirectURIs []string
}

// pkceChallengeLen is the length of an unpadded base64url SHA-256 hash.
const pkceChallengeLen = 43

// The error codes a client gets in the redirect when a sign-in fails.
const (
	errorAccessDenied    = "access_denied"
	errorEmailUnverified = "email_unverified"
	errorFailed          = "failed"
)

// callbackURL returns the address the provider sends the browser back to.
func (s SocialSignIn) callbackURL(provider string) string {
	return s.PublicBaseURL + "/auth/" + url.PathEscape(provider) + "/callback"
}

// isPKCEChallenge reports whether a value has the shape of an S256 challenge.
func isPKCEChallenge(value string) bool {
	if len(value) != pkceChallengeLen {
		return false
	}

	_, err := base64.RawURLEncoding.DecodeString(value)

	return err == nil
}

// StartSocialSignIn stores a flow and redirects the browser to the provider.
func (s Server) StartSocialSignIn(ctx context.Context, request api.StartSocialSignInRequestObject) (api.StartSocialSignInResponseObject, error) {
	provider, ok := s.Social.Providers[request.Provider]
	if !ok {
		return api.StartSocialSignIn404JSONResponse{Message: "This sign-in method is not available."}, nil
	}

	if !s.limits.byAddress.Allow(clientAddress(ctx)) {
		return nil, errTooManyRequests
	}

	params := request.Params

	if !slices.Contains(s.Social.RedirectURIs, params.RedirectUri) {
		return api.StartSocialSignIn400JSONResponse{Message: "The redirect address is not allowed."}, nil
	}

	if !isPKCEChallenge(params.CodeChallenge) {
		return api.StartSocialSignIn400JSONResponse{Message: "The code challenge is not valid."}, nil
	}

	timeZone := ""
	if params.TimeZone != nil {
		timeZone = *params.TimeZone

		_, err := workspaces.ValidateTimeZone(timeZone)
		if err != nil {
			return api.StartSocialSignIn400JSONResponse{Message: accounts.ErrInvalidTimeZone.Error()}, nil
		}
	}

	flow, err := newFlow(provider.ID, params.RedirectUri, params.CodeChallenge, timeZone)
	if err != nil {
		return nil, err
	}

	err = s.Accounts.StartFlow(ctx, flow)
	if err != nil {
		return nil, err
	}

	location := provider.AuthorizeURL(
		s.Social.callbackURL(provider.ID), flow.State, flow.Nonce, auth.PKCEChallenge(flow.ProviderVerifier),
	)

	return api.StartSocialSignIn302Response{
		Headers: api.StartSocialSignIn302ResponseHeaders{Location: location},
	}, nil
}

// newFlow makes a flow with fresh random state, nonce and provider PKCE verifier.
func newFlow(provider, redirectURI, clientChallenge, timeZone string) (accounts.Flow, error) {
	flow := accounts.Flow{
		Provider: provider, RedirectURI: redirectURI, ClientChallenge: clientChallenge, TimeZone: timeZone,
	}

	for _, field := range []*string{&flow.State, &flow.Nonce, &flow.ProviderVerifier} {
		value, err := auth.NewSessionToken()
		if err != nil {
			return accounts.Flow{}, err
		}

		*field = value
	}

	return flow, nil
}

// FinishSocialSignIn handles the provider's callback: it signs the user in and redirects the browser
// to the client with a one-time code, or with an error code.
func (s Server) FinishSocialSignIn(ctx context.Context, request api.FinishSocialSignInRequestObject) (api.FinishSocialSignInResponseObject, error) {
	provider, ok := s.Social.Providers[request.Provider]
	if !ok {
		return api.FinishSocialSignIn404JSONResponse{Message: "This sign-in method is not available."}, nil
	}

	if !s.limits.byAddress.Allow(clientAddress(ctx)) {
		return nil, errTooManyRequests
	}

	params := request.Params

	if params.State == nil {
		return api.FinishSocialSignIn400JSONResponse{Message: "The sign-in is not valid or has expired."}, nil
	}

	flow, err := s.Accounts.ClaimFlow(ctx, *params.State)
	if errors.Is(err, accounts.ErrInvalidFlow) || (err == nil && flow.Provider != provider.ID) {
		return api.FinishSocialSignIn400JSONResponse{Message: accounts.ErrInvalidFlow.Error()}, nil
	}

	if err != nil {
		return nil, err
	}

	redirect := func(values map[string]string) (api.FinishSocialSignInResponseObject, error) {
		location, err := withQuery(flow.RedirectURI, values)
		if err != nil {
			return nil, err
		}

		return api.FinishSocialSignIn302Response{
			Headers: api.FinishSocialSignIn302ResponseHeaders{Location: location},
		}, nil
	}

	if params.Error != nil {
		code := errorFailed
		if *params.Error == "access_denied" {
			code = errorAccessDenied
		}

		return redirect(map[string]string{"error": code})
	}

	if params.Code == nil {
		return redirect(map[string]string{"error": errorFailed})
	}

	identity, err := s.Social.Client.Exchange(
		ctx, provider, *params.Code, flow.ProviderVerifier, s.Social.callbackURL(provider.ID), flow.Nonce,
	)
	if err != nil {
		slog.Warn("social sign-in failed at the provider", "provider", provider.ID, "error", err)

		return redirect(map[string]string{"error": errorFailed})
	}

	user, err := s.Accounts.SignInWithProvider(ctx, accounts.SocialProfile{
		Provider:      provider.ID,
		Subject:       identity.Subject,
		Email:         identity.Email,
		EmailVerified: identity.EmailVerified,
		Name:          identity.Name,
	}, flow.TimeZone)

	switch {
	case errors.Is(err, accounts.ErrEmailTaken):
		return redirect(map[string]string{"error": errorEmailUnverified})
	case accounts.IsInvalidInput(err):
		return redirect(map[string]string{"error": errorFailed})
	case err != nil:
		return nil, err
	}

	code, err := s.Accounts.FinishFlow(ctx, flow.State, user.ID)
	if err != nil {
		return nil, err
	}

	return redirect(map[string]string{"code": code})
}

// withQuery returns the address with the values added to its query.
func withQuery(address string, values map[string]string) (string, error) {
	parsed, err := url.Parse(address)
	if err != nil {
		return "", err
	}

	query := parsed.Query()
	for key, value := range values {
		query.Set(key, value)
	}

	parsed.RawQuery = query.Encode()

	return parsed.String(), nil
}

// ExchangeSocialSignIn trades the one-time code of a finished sign-in for a session.
func (s Server) ExchangeSocialSignIn(ctx context.Context, request api.ExchangeSocialSignInRequestObject) (api.ExchangeSocialSignInResponseObject, error) {
	if !s.limits.byAddress.Allow(clientAddress(ctx)) {
		return nil, errTooManyRequests
	}

	body := request.Body

	user, err := s.Accounts.ExchangeFlow(ctx, body.Code, body.CodeVerifier)
	if errors.Is(err, accounts.ErrInvalidFlow) {
		return api.ExchangeSocialSignIn401JSONResponse{Message: err.Error()}, nil
	}

	if err != nil {
		return nil, err
	}

	token, err := s.Accounts.StartSession(ctx, user.ID, userAgent(ctx))
	if err != nil {
		return nil, err
	}

	return api.ExchangeSocialSignIn200JSONResponse{User: toAPIUser(user), Token: token}, nil
}
