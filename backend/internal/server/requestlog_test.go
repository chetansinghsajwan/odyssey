package server_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/chetansinghsajwan/odyssey/backend/internal/logging"
	"github.com/chetansinghsajwan/odyssey/backend/internal/server"
)

// captureLog replaces the default logger with one that writes JSON into the returned buffer, and
// puts the old one back when the test ends.
func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()

	var out bytes.Buffer

	previous := slog.Default()
	slog.SetDefault(logging.New(&out, slog.LevelDebug, logging.JSON))
	t.Cleanup(func() { slog.SetDefault(previous) })

	return &out
}

// TestRequestLogWritesTheRequestID checks that a request gets an X-Request-Id header and that the
// log entry of a 404 is a warning with the same ID and the status.
func TestRequestLogWritesTheRequestID(t *testing.T) {
	out := captureLog(t)

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/no-such-route", nil)

	server.New(server.Dependencies{}).ServeHTTP(response, request)

	id := response.Header().Get("X-Request-Id")
	if id == "" {
		t.Fatal("the response has no X-Request-Id header")
	}

	var entry map[string]any

	err := json.Unmarshal(out.Bytes(), &entry)
	if err != nil {
		t.Fatalf("the log entry is not JSON: %v", err)
	}

	if entry["severity"] != "WARNING" || entry["request_id"] != id || entry["status"] != float64(404) {
		t.Errorf("entry = %v, want a WARNING with request_id %s and status 404", entry, id)
	}
}

// TestRequestLogKeepsSuccessAtDebug checks that a request that succeeds is logged at debug level,
// so it does not show at the default level.
func TestRequestLogKeepsSuccessAtDebug(t *testing.T) {
	out := captureLog(t)

	response := get(t, fakeDatabase{}, "/readyz")
	if response.Code != http.StatusOK {
		t.Fatalf("GET /readyz = %d, want 200", response.Code)
	}

	var entry map[string]any

	err := json.Unmarshal(out.Bytes(), &entry)
	if err != nil {
		t.Fatalf("the log entry is not JSON: %v", err)
	}

	if entry["severity"] != "DEBUG" {
		t.Errorf("severity = %v, want DEBUG", entry["severity"])
	}
}
