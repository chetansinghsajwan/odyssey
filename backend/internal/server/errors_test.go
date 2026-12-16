package server

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/chetansinghsajwan/odyssey/backend/internal/auth"
	"github.com/chetansinghsajwan/odyssey/backend/internal/receipts"
)

// TestWriteErrorMapsSharedErrors checks the status of the errors that come from other packages.
func TestWriteErrorMapsSharedErrors(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want int
	}{
		{"missing receipt file", fmt.Errorf("open: %w", receipts.ErrNotFound), http.StatusNotFound},
		{"hash slots full", fmt.Errorf("verify: %w", auth.ErrBusy), http.StatusServiceUnavailable},
		{"rate limit", errTooManyRequests, http.StatusTooManyRequests},
		{"other", errors.New("boom"), http.StatusInternalServerError},
	}

	for _, c := range cases {
		response := httptest.NewRecorder()
		writeError(response, httptest.NewRequest(http.MethodGet, "/", nil), c.err)

		if response.Code != c.want {
			t.Errorf("%s: status = %d, want %d", c.name, response.Code, c.want)
		}
	}
}

// TestRequestAddress checks that X-Forwarded-For is used only behind a trusted proxy.
func TestRequestAddress(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.RemoteAddr = "192.0.2.7:5555"
	request.Header.Set("X-Forwarded-For", " 203.0.113.9 , 10.0.0.1")

	if got := requestAddress(request, false); got != "192.0.2.7" {
		t.Errorf("untrusted address = %q, want the connection's 192.0.2.7", got)
	}

	if got := requestAddress(request, true); got != "203.0.113.9" {
		t.Errorf("trusted address = %q, want the left-most 203.0.113.9", got)
	}

	request.Header.Del("X-Forwarded-For")

	if got := requestAddress(request, true); got != "192.0.2.7" {
		t.Errorf("trusted address without the header = %q, want 192.0.2.7", got)
	}
}
