package server

import (
	"context"
	"crypto/rand"
	"log/slog"
	"net/http"
	"time"
)

// statusRecorder remembers the status and the size of a response while passing it on.
type statusRecorder struct {
	http.ResponseWriter

	// status is the status code sent, or 0 when the handler sent none yet.
	status int

	// bytes is how many bytes of the body were sent.
	bytes int
}

// WriteHeader records the status and passes it on.
func (r *statusRecorder) WriteHeader(status int) {
	if r.status == 0 {
		r.status = status
	}

	r.ResponseWriter.WriteHeader(status)
}

// Write records the size, and the implicit 200 status, and passes the body on.
func (r *statusRecorder) Write(body []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}

	written, err := r.ResponseWriter.Write(body)
	r.bytes += written

	return written, err
}

// Unwrap lets http.ResponseController reach the real writer, for flushing and deadlines.
func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

// logRequests gives each request an ID, sends it back in the X-Request-Id header and logs one
// entry when the request is done. The entry is an error for a 5xx answer and a warning for a 4xx
// one. Other requests log at debug level, because the host (Cloud Run) already records every
// request, so the app's own entry is for a developer who asks for it with LOG_LEVEL=debug.
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := rand.Text()
		w.Header().Set("X-Request-Id", id)

		recorder := &statusRecorder{ResponseWriter: w}
		start := time.Now()

		next.ServeHTTP(recorder, r.WithContext(context.WithValue(r.Context(), requestIDKey, id)))

		status := recorder.status
		if status == 0 {
			status = http.StatusOK
		}

		slog.Log(r.Context(), requestLevel(status), "request",
			"request_id", id,
			"method", r.Method,
			"path", r.URL.Path,
			"status", status,
			"bytes", recorder.bytes,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

// requestLevel is the log level of a request that ended with the status.
func requestLevel(status int) slog.Level {
	switch {
	case status >= http.StatusInternalServerError:
		return slog.LevelError
	case status >= http.StatusBadRequest:
		return slog.LevelWarn
	}

	return slog.LevelDebug
}
