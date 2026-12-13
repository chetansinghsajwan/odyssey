package server

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// healthResponse is the body of GET /healthz.
type healthResponse struct {
	// Status is "ok" while the server can handle requests.
	Status string `json:"status"`
}

// handleHealth tells Cloud Run and other callers that the server is up.
func handleHealth(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	err := json.NewEncoder(w).Encode(healthResponse{Status: "ok"})
	if err != nil {
		// The status line is already sent, so the only thing left is to record the failure.
		slog.Error("write health response", "error", err)
	}
}
