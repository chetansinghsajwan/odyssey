package server

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/finance"
	"github.com/chetansinghsajwan/odyssey/backend/internal/tasks"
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

// statusOf returns the HTTP status code for a kind of tasks.Error.
func statusOf(kind tasks.Kind) int {
	switch kind {
	case tasks.KindNotFound:
		return http.StatusNotFound
	case tasks.KindInvalid:
		return http.StatusBadRequest
	case tasks.KindConflict:
		return http.StatusConflict
	case tasks.KindForbidden:
		return http.StatusForbidden
	}

	return http.StatusInternalServerError
}

// financeStatusOf returns the HTTP status code for a kind of finance.Error.
func financeStatusOf(kind finance.ErrorKind) int {
	switch kind {
	case finance.KindNotFound:
		return http.StatusNotFound
	case finance.KindInvalid:
		return http.StatusBadRequest
	case finance.KindConflict:
		return http.StatusConflict
	}

	return http.StatusInternalServerError
}

// writeError answers an error a handler or the session middleware returned. A request that is not
// signed in gets 401 and an error the user caused gets its own status with the message written for
// them. Anything else is a server fault: 500, with the cause logged and not shown to the client.
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, errUnauthorized) {
		writeJSONError(w, http.StatusUnauthorized, "Sign in to use this route.")

		return
	}

	var userError *tasks.Error
	if errors.As(err, &userError) {
		writeJSONError(w, statusOf(userError.Kind), userError.Message)

		return
	}

	var financeError *finance.Error
	if errors.As(err, &financeError) {
		writeJSONError(w, financeStatusOf(financeError.Kind), financeError.Message)

		return
	}

	slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	writeJSONError(w, http.StatusInternalServerError, "Something went wrong on the server.")
}
