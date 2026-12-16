package server

import (
	"context"
	"errors"
	"strings"

	"github.com/chetansinghsajwan/odyssey/backend/internal/accounts"
	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
)

// toAPIUser converts a user to the API's User.
func toAPIUser(user accounts.User) api.User {
	return api.User{Id: user.ID, Email: user.Email, DisplayName: user.DisplayName}
}

// SignUp creates an account and signs the client in.
func (s Server) SignUp(ctx context.Context, request api.SignUpRequestObject) (api.SignUpResponseObject, error) {
	body := request.Body

	err := s.limits.allow(ctx, body.Email)
	if err != nil {
		return nil, err
	}

	timeZone := ""
	if body.TimeZone != nil {
		timeZone = *body.TimeZone
	}

	user, err := s.Accounts.SignUp(ctx, body.Email, body.Password, body.DisplayName, timeZone)
	if errors.Is(err, accounts.ErrEmailTaken) {
		return api.SignUp409JSONResponse{Message: err.Error()}, nil
	}

	if isInvalidInput(err) {
		return api.SignUp400JSONResponse{Message: err.Error()}, nil
	}

	if err != nil {
		return nil, err
	}

	token, err := s.Accounts.StartSession(ctx, user.ID, userAgent(ctx))
	if err != nil {
		return nil, err
	}

	return api.SignUp201JSONResponse{User: toAPIUser(user), Token: token}, nil
}

// maxLimitKeyLen is the most characters of an email that count towards its rate limit key, so a
// huge email cannot fill the limiter's memory.
const maxLimitKeyLen = 320

// allow counts a sign-in or sign-up attempt against the client address and the email, and returns
// errTooManyRequests when either has made too many. It runs before any password is hashed and
// before sign-up says whether an email is taken.
func (l *authLimits) allow(ctx context.Context, email string) error {
	key := strings.ToLower(strings.TrimSpace(email))
	if len(key) > maxLimitKeyLen {
		key = key[:maxLimitKeyLen]
	}

	if !l.byAddress.Allow(clientAddress(ctx)) || !l.byEmail.Allow(key) {
		return errTooManyRequests
	}

	return nil
}

// isInvalidInput reports whether an error means the email or the password the user typed is not
// acceptable, which is a 400 and not a server fault.
func isInvalidInput(err error) bool {
	return errors.Is(err, accounts.ErrInvalidEmail) ||
		errors.Is(err, accounts.ErrPasswordTooShort) ||
		errors.Is(err, accounts.ErrPasswordTooLong) ||
		errors.Is(err, accounts.ErrInvalidTimeZone)
}

// SignIn checks the email and the password and signs the client in.
func (s Server) SignIn(ctx context.Context, request api.SignInRequestObject) (api.SignInResponseObject, error) {
	body := request.Body

	err := s.limits.allow(ctx, body.Email)
	if err != nil {
		return nil, err
	}

	user, err := s.Accounts.SignIn(ctx, body.Email, body.Password)
	if errors.Is(err, accounts.ErrInvalidCredentials) {
		return api.SignIn401JSONResponse{Message: err.Error()}, nil
	}

	if err != nil {
		return nil, err
	}

	token, err := s.Accounts.StartSession(ctx, user.ID, userAgent(ctx))
	if err != nil {
		return nil, err
	}

	return api.SignIn200JSONResponse{User: toAPIUser(user), Token: token}, nil
}

// SignOut ends the session the request came with.
func (s Server) SignOut(ctx context.Context, _ api.SignOutRequestObject) (api.SignOutResponseObject, error) {
	token, ok := currentToken(ctx)
	if !ok {
		// The session middleware sets the token for every route that is not public, so this is a
		// mistake in the code and not something the client did.
		return nil, errors.New("sign-out ran without a session token in the context")
	}

	err := s.Accounts.SignOut(ctx, token)
	if err != nil {
		return nil, err
	}

	return api.SignOut204Response{}, nil
}

// GetMe returns the signed-in user.
func (s Server) GetMe(ctx context.Context, _ api.GetMeRequestObject) (api.GetMeResponseObject, error) {
	user, ok := currentUser(ctx)
	if !ok {
		return nil, errors.New("get-me ran without a user in the context")
	}

	return api.GetMe200JSONResponse(toAPIUser(user)), nil
}
