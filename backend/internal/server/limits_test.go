package server

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// readAll is a handler that reads the whole body and reports whether the read worked and whether
// the request has a deadline, in the status and a header.
var readAll = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	_, err := io.Copy(io.Discard, r.Body)

	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		w.WriteHeader(http.StatusRequestEntityTooLarge)

		return
	}

	_, hasDeadline := r.Context().Deadline()
	if hasDeadline {
		w.Header().Set("X-Deadline", "yes")
	}
})

// TestLimitRequests checks the body caps and the deadline of ordinary and receipt requests.
func TestLimitRequests(t *testing.T) {
	const megabyte = 1 << 20

	cases := []struct {
		name         string
		method       string
		path         string
		bodyBytes    int
		wantStatus   int
		wantDeadline bool
	}{
		{"small body", http.MethodPost, "/auth/sign-in", 1000, http.StatusOK, true},
		{"body over 1 MiB", http.MethodPost, "/auth/sign-in", 2 * megabyte, http.StatusRequestEntityTooLarge, false},
		{"receipt upload", http.MethodPut, "/workspaces/w/transactions/t/receipt", 5 * megabyte, http.StatusOK, false},
		{"receipt over the cap", http.MethodPut, "/workspaces/w/transactions/t/receipt", 12 * megabyte, http.StatusRequestEntityTooLarge, false},
		{"receipt download", http.MethodGet, "/workspaces/w/transactions/t/receipt", 0, http.StatusOK, false},
		{"receipt delete", http.MethodDelete, "/workspaces/w/transactions/t/receipt", 0, http.StatusOK, true},
	}

	for _, c := range cases {
		request := httptest.NewRequest(c.method, c.path, strings.NewReader(strings.Repeat("x", c.bodyBytes)))
		response := httptest.NewRecorder()

		limitRequests(readAll).ServeHTTP(response, request)

		hasDeadline := response.Header().Get("X-Deadline") == "yes"
		if response.Code != c.wantStatus || hasDeadline != c.wantDeadline {
			t.Errorf("%s: status %d, deadline %v, want %d, %v", c.name, response.Code, hasDeadline, c.wantStatus, c.wantDeadline)
		}
	}
}
