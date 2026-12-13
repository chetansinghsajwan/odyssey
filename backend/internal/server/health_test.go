package server_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chetansinghsajwan/odyssey/backend/internal/server"
)

// TestHealthReportsOk checks that GET /healthz answers 200 with the "ok" status.
func TestHealthReportsOk(t *testing.T) {
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)

	server.New().ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}

	if !strings.Contains(response.Body.String(), `"status":"ok"`) {
		t.Fatalf("body = %q, want it to contain the ok status", response.Body.String())
	}
}

// TestUnknownRouteIsNotFound checks that a path outside the API answers 404.
func TestUnknownRouteIsNotFound(t *testing.T) {
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/nope", nil)

	server.New().ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}
}
