package server_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chetansinghsajwan/odyssey/backend/internal/server"
)

// fakeDatabase is a Pinger that answers with a fixed result.
type fakeDatabase struct {
	// err is returned by Ping, or nil when the database is up.
	err error
}

// Ping returns the fixed result.
func (f fakeDatabase) Ping(context.Context) error {
	return f.err
}

// get sends a GET request to a fresh server and returns the response.
func get(t *testing.T, database server.Pinger, path string) *httptest.ResponseRecorder {
	t.Helper()

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, path, nil)

	server.New(server.Dependencies{Database: database}).ServeHTTP(response, request)

	return response
}

// TestHealthReportsOk checks that GET /healthz answers 200 with the "ok" status.
func TestHealthReportsOk(t *testing.T) {
	response := get(t, fakeDatabase{}, "/healthz")

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}

	if !strings.Contains(response.Body.String(), `"status":"ok"`) {
		t.Fatalf("body = %q, want it to contain the ok status", response.Body.String())
	}
}

// TestHealthIgnoresTheDatabase checks that GET /healthz still answers 200 when the database is
// down, because it only reports that the process is alive.
func TestHealthIgnoresTheDatabase(t *testing.T) {
	response := get(t, fakeDatabase{err: errors.New("down")}, "/healthz")

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
}

// TestReadyReportsOk checks that GET /readyz answers 200 when the database answers.
func TestReadyReportsOk(t *testing.T) {
	response := get(t, fakeDatabase{}, "/readyz")

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}

	if !strings.Contains(response.Body.String(), `"status":"ok"`) {
		t.Fatalf("body = %q, want it to contain the ok status", response.Body.String())
	}
}

// TestReadyReportsUnavailable checks that GET /readyz answers 503 when the database is down.
func TestReadyReportsUnavailable(t *testing.T) {
	response := get(t, fakeDatabase{err: errors.New("down")}, "/readyz")

	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusServiceUnavailable)
	}

	if !strings.Contains(response.Body.String(), `"status":"unavailable"`) {
		t.Fatalf("body = %q, want it to contain the unavailable status", response.Body.String())
	}
}

// TestUnknownRouteIsNotFound checks that a path outside the API answers 404.
func TestUnknownRouteIsNotFound(t *testing.T) {
	response := get(t, fakeDatabase{}, "/nope")

	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}
}
