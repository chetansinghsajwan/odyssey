package server

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/auth"
	"github.com/chetansinghsajwan/odyssey/backend/internal/avatars"
	"github.com/chetansinghsajwan/odyssey/backend/internal/finance"
	"github.com/chetansinghsajwan/odyssey/backend/internal/habits"
	"github.com/chetansinghsajwan/odyssey/backend/internal/mood"
	"github.com/chetansinghsajwan/odyssey/backend/internal/notes"
	"github.com/chetansinghsajwan/odyssey/backend/internal/projects"
	"github.com/chetansinghsajwan/odyssey/backend/internal/receipts"
	"github.com/chetansinghsajwan/odyssey/backend/internal/tasks"
	"github.com/chetansinghsajwan/odyssey/backend/internal/timeentries"
)

// errTooManyRequests means a client or an email made too many sign-in or sign-up attempts.
// writeError turns it into a 429 response.
var errTooManyRequests = errors.New("too many requests")

// retryAfterSeconds is the Retry-After value sent with a 429 or a 503, in seconds.
const retryAfterSeconds = 30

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
// A body over the size limit gets 413.
func writeBadRequest(w http.ResponseWriter, _ *http.Request, err error) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		writeJSONError(w, http.StatusRequestEntityTooLarge, "The request body is too large.")

		return
	}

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

// projectStatusOf returns the HTTP status code for a kind of projects.Error.
func projectStatusOf(kind projects.Kind) int {
	switch kind {
	case projects.KindNotFound:
		return http.StatusNotFound
	case projects.KindInvalid:
		return http.StatusBadRequest
	case projects.KindConflict:
		return http.StatusConflict
	}

	return http.StatusInternalServerError
}

// noteStatusOf returns the HTTP status code for a kind of notes.Error.
func noteStatusOf(kind notes.Kind) int {
	switch kind {
	case notes.KindNotFound:
		return http.StatusNotFound
	case notes.KindInvalid:
		return http.StatusBadRequest
	}

	return http.StatusInternalServerError
}

// timeEntryStatusOf returns the HTTP status code for a kind of timeentries.Error.
func timeEntryStatusOf(kind timeentries.Kind) int {
	switch kind {
	case timeentries.KindNotFound:
		return http.StatusNotFound
	case timeentries.KindInvalid:
		return http.StatusBadRequest
	case timeentries.KindConflict:
		return http.StatusConflict
	}

	return http.StatusInternalServerError
}

// habitStatusOf returns the HTTP status code for a kind of habits.Error.
func habitStatusOf(kind habits.Kind) int {
	switch kind {
	case habits.KindNotFound:
		return http.StatusNotFound
	case habits.KindInvalid:
		return http.StatusBadRequest
	case habits.KindConflict:
		return http.StatusConflict
	}

	return http.StatusInternalServerError
}

// moodStatusOf returns the HTTP status code for a kind of mood.Error.
func moodStatusOf(kind mood.Kind) int {
	switch kind {
	case mood.KindNotFound:
		return http.StatusNotFound
	case mood.KindInvalid:
		return http.StatusBadRequest
	}

	return http.StatusInternalServerError
}

// avatarStatusOf returns the HTTP status code for a kind of avatars.Error.
func avatarStatusOf(kind avatars.Kind) int {
	switch kind {
	case avatars.KindNotFound:
		return http.StatusNotFound
	case avatars.KindInvalid:
		return http.StatusBadRequest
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

	if errors.Is(err, errTooManyRequests) {
		w.Header().Set("Retry-After", strconv.Itoa(retryAfterSeconds))
		writeJSONError(w, http.StatusTooManyRequests, "Too many attempts. Wait a moment and try again.")

		return
	}

	if errors.Is(err, auth.ErrBusy) {
		w.Header().Set("Retry-After", strconv.Itoa(retryAfterSeconds))
		writeJSONError(w, http.StatusServiceUnavailable, "The server is busy. Try again in a moment.")

		return
	}

	if errors.Is(err, receipts.ErrNotFound) {
		writeJSONError(w, http.StatusNotFound, "The receipt file is missing.")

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

	var projectError *projects.Error
	if errors.As(err, &projectError) {
		writeJSONError(w, projectStatusOf(projectError.Kind), projectError.Message)

		return
	}

	var noteError *notes.Error
	if errors.As(err, &noteError) {
		writeJSONError(w, noteStatusOf(noteError.Kind), noteError.Message)

		return
	}

	var timeEntryError *timeentries.Error
	if errors.As(err, &timeEntryError) {
		writeJSONError(w, timeEntryStatusOf(timeEntryError.Kind), timeEntryError.Message)

		return
	}

	var habitError *habits.Error
	if errors.As(err, &habitError) {
		writeJSONError(w, habitStatusOf(habitError.Kind), habitError.Message)

		return
	}

	var moodError *mood.Error
	if errors.As(err, &moodError) {
		writeJSONError(w, moodStatusOf(moodError.Kind), moodError.Message)

		return
	}

	var avatarError *avatars.Error
	if errors.As(err, &avatarError) {
		writeJSONError(w, avatarStatusOf(avatarError.Kind), avatarError.Message)

		return
	}

	slog.Error("request failed", "request_id", requestID(r.Context()), "method", r.Method, "path", r.URL.Path, "error", err)
	writeJSONError(w, http.StatusInternalServerError, "Something went wrong on the server.")
}
