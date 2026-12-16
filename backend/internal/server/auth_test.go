package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/accounts"
	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/server"
	"github.com/chetansinghsajwan/odyssey/backend/internal/tasks"
	"github.com/chetansinghsajwan/odyssey/backend/internal/testdb"
	"github.com/chetansinghsajwan/odyssey/backend/internal/workspaces"
)

// newAuthServer returns a handler backed by the test database, and a fresh email no other test uses.
func newAuthServer(t *testing.T) (http.Handler, string) {
	t.Helper()

	pool := testdb.Open(t)

	handler := server.New(server.Dependencies{
		Database:   pool,
		Accounts:   accounts.New(pool),
		Workspaces: workspaces.NewStore(pool),
		Tasks:      tasks.New(pool),
	})

	return handler, uuid.NewString() + "@example.com"
}

// send sends a JSON request with an optional bearer token and returns the response.
func send(t *testing.T, handler http.Handler, method, path, body, token string) *httptest.ResponseRecorder {
	t.Helper()

	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")

	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	return response
}

// decodeSession reads a Session from a response body.
func decodeSession(t *testing.T, response *httptest.ResponseRecorder) api.Session {
	t.Helper()

	var session api.Session

	err := json.NewDecoder(response.Body).Decode(&session)
	if err != nil {
		t.Fatalf("decode session: %v (body %q)", err, response.Body.String())
	}

	return session
}

// TestSignUpSignInMeSignOut walks the whole flow: sign up, call a protected route with the
// token, sign in again, sign out, and check the token stops working.
func TestSignUpSignInMeSignOut(t *testing.T) {
	handler, email := newAuthServer(t)

	response := send(t, handler, http.MethodPost, "/auth/sign-up",
		`{"email":"`+email+`","password":"a long enough password","displayName":"Ada"}`, "")
	if response.Code != http.StatusCreated {
		t.Fatalf("sign-up status = %d, want 201 (body %q)", response.Code, response.Body.String())
	}

	token := decodeSession(t, response).Token

	response = send(t, handler, http.MethodGet, "/me", "", token)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), email) {
		t.Fatalf("me = %d %q, want 200 with the email", response.Code, response.Body.String())
	}

	response = send(t, handler, http.MethodPost, "/auth/sign-in",
		`{"email":"`+email+`","password":"a long enough password"}`, "")
	if response.Code != http.StatusOK {
		t.Fatalf("sign-in status = %d, want 200 (body %q)", response.Code, response.Body.String())
	}

	response = send(t, handler, http.MethodPost, "/auth/sign-out", "", token)
	if response.Code != http.StatusNoContent {
		t.Fatalf("sign-out status = %d, want 204", response.Code)
	}

	response = send(t, handler, http.MethodGet, "/me", "", token)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("me after sign-out = %d, want 401", response.Code)
	}
}

// TestProtectedRoutesNeedASession checks that a route that is not public answers 401 without a
// token, with a wrong token and with the wrong scheme.
func TestProtectedRoutesNeedASession(t *testing.T) {
	handler, _ := newAuthServer(t)

	response := send(t, handler, http.MethodGet, "/me", "", "")
	if response.Code != http.StatusUnauthorized {
		t.Errorf("no token: status = %d, want 401", response.Code)
	}

	response = send(t, handler, http.MethodGet, "/me", "", "not a real token")
	if response.Code != http.StatusUnauthorized {
		t.Errorf("wrong token: status = %d, want 401", response.Code)
	}

	request := httptest.NewRequest(http.MethodGet, "/me", nil)
	request.Header.Set("Authorization", "Basic abc")

	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Errorf("wrong scheme: status = %d, want 401", response.Code)
	}
}

// TestSignUpErrors checks the status codes of a bad email, a short password, a duplicate email and
// a body that is not JSON.
func TestSignUpErrors(t *testing.T) {
	handler, email := newAuthServer(t)

	cases := []struct {
		name string
		body string
		want int
	}{
		{"bad email", `{"email":"nope","password":"a long enough password","displayName":"A"}`, http.StatusBadRequest},
		{"short password", `{"email":"` + email + `","password":"short","displayName":"A"}`, http.StatusBadRequest},
		{"not json", `not json`, http.StatusBadRequest},
		{"missing field", `{"email":"` + email + `"}`, http.StatusBadRequest},
	}

	for _, c := range cases {
		response := send(t, handler, http.MethodPost, "/auth/sign-up", c.body, "")
		if response.Code != c.want {
			t.Errorf("%s: status = %d, want %d (body %q)", c.name, response.Code, c.want, response.Body.String())
		}
	}

	good := `{"email":"` + email + `","password":"a long enough password","displayName":"A"}`

	response := send(t, handler, http.MethodPost, "/auth/sign-up", good, "")
	if response.Code != http.StatusCreated {
		t.Fatalf("first sign-up status = %d, want 201", response.Code)
	}

	response = send(t, handler, http.MethodPost, "/auth/sign-up", good, "")
	if response.Code != http.StatusConflict {
		t.Errorf("duplicate sign-up status = %d, want 409", response.Code)
	}
}

// TestSignInWrongPassword checks that a wrong password answers 401 and does not return a token.
func TestSignInWrongPassword(t *testing.T) {
	handler, email := newAuthServer(t)

	send(t, handler, http.MethodPost, "/auth/sign-up",
		`{"email":"`+email+`","password":"a long enough password","displayName":"A"}`, "")

	response := send(t, handler, http.MethodPost, "/auth/sign-in",
		`{"email":"`+email+`","password":"the wrong password"}`, "")
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", response.Code)
	}

	if strings.Contains(response.Body.String(), "token") {
		t.Fatalf("body = %q, want no token", response.Body.String())
	}
}

// TestSignInIsRateLimitedPerEmail checks that the attempts on one email stop with 429 after the
// burst, and that another email from the same client still gets through.
func TestSignInIsRateLimitedPerEmail(t *testing.T) {
	handler, email := newAuthServer(t)
	body := `{"email":"` + email + `","password":"the wrong password"}`

	for i := range 5 {
		response := send(t, handler, http.MethodPost, "/auth/sign-in", body, "")
		if response.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d status = %d, want 401", i+1, response.Code)
		}
	}

	response := send(t, handler, http.MethodPost, "/auth/sign-in", body, "")
	if response.Code != http.StatusTooManyRequests || response.Header().Get("Retry-After") == "" {
		t.Fatalf("sixth attempt status = %d, headers %v, want 429 with Retry-After", response.Code, response.Header())
	}

	// The email is counted without its case or its spaces.
	response = send(t, handler, http.MethodPost, "/auth/sign-up",
		`{"email":" `+strings.ToUpper(email)+`","password":"a long enough password","displayName":"Ada"}`, "")
	if response.Code != http.StatusTooManyRequests {
		t.Errorf("sign-up on the limited email status = %d, want 429", response.Code)
	}

	response = send(t, handler, http.MethodPost, "/auth/sign-in",
		`{"email":"`+uuid.NewString()+`@example.com","password":"the wrong password"}`, "")
	if response.Code != http.StatusUnauthorized {
		t.Errorf("another email status = %d, want 401", response.Code)
	}
}
