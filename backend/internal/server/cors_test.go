package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestWithCORS checks the preflight answer, the headers on a normal request, and that an origin
// outside the list gets none.
func TestWithCORS(t *testing.T) {
	reached := false
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached = true })
	handler := withCORS([]string{"tauri://localhost", "https://app.example.com"}, next)

	send := func(method, origin string, preflight bool) *httptest.ResponseRecorder {
		reached = false
		request := httptest.NewRequest(method, "/me", nil)

		if origin != "" {
			request.Header.Set("Origin", origin)
		}

		if preflight {
			request.Header.Set("Access-Control-Request-Method", "GET")
		}

		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)

		return response
	}

	response := send(http.MethodOptions, "tauri://localhost", true)
	header := response.Header()

	if response.Code != http.StatusNoContent || reached ||
		header.Get("Access-Control-Allow-Origin") != "tauri://localhost" ||
		header.Get("Access-Control-Allow-Headers") != "Authorization, Content-Type" ||
		header.Get("Access-Control-Allow-Methods") == "" ||
		header.Get("Access-Control-Allow-Credentials") != "" {
		t.Errorf("preflight = %d, reached %v, headers %v", response.Code, reached, header)
	}

	response = send(http.MethodGet, "https://app.example.com", false)
	if !reached || response.Header().Get("Access-Control-Allow-Origin") != "https://app.example.com" {
		t.Errorf("allowed request: reached %v, headers %v", reached, response.Header())
	}

	for _, origin := range []string{"https://evil.example.com", ""} {
		response = send(http.MethodGet, origin, false)
		if !reached || response.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Errorf("origin %q: reached %v, headers %v, want no CORS headers", origin, reached, response.Header())
		}
	}

	response = send(http.MethodOptions, "https://evil.example.com", true)
	if response.Header().Get("Access-Control-Allow-Origin") != "" || response.Header().Get("Access-Control-Allow-Methods") != "" {
		t.Errorf("preflight from a stranger got headers %v", response.Header())
	}
}
