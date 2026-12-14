package server

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
)

// writeJSONError sends an api.Error body with a status code.
func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	err := json.NewEncoder(w).Encode(api.Error{Message: message})
	if err != nil {
		// The status line is already sent, so the only thing left is to record the failure.
		slog.Error("write error response", "status", status, "error", err)
	}
}

// writeBadRequest answers a request whose body or parameters the generated code could not read.
func writeBadRequest(w http.ResponseWriter, _ *http.Request, err error) {
	writeJSONError(w, http.StatusBadRequest, err.Error())
}

// writeError answers an error a handler or the session middleware returned: 401 when the request
// is not signed in, and 500 for anything else, with the cause logged and not shown to the client.
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, errUnauthorized) {
		writeJSONError(w, http.StatusUnauthorized, "Sign in to use this route.")

		return
	}

	slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	writeJSONError(w, http.StatusInternalServerError, "Something went wrong on the server.")
}
