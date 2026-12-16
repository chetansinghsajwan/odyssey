package server

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/chetansinghsajwan/odyssey/backend/internal/receipts"
)

// The size and time limits of a request. A receipt upload may carry a file of up to
// receipts.MaxSizeBytes, so its body limit has room for that, and receipt transfers have no
// request deadline because a slow phone connection can need more than 30 seconds.
const (
	maxBodyBytes        = 1 << 20
	maxReceiptBodyBytes = receipts.MaxSizeBytes + 1<<20
	requestTimeout      = 30 * time.Second
)

// isReceiptTransfer reports whether a request uploads or downloads a receipt file.
func isReceiptTransfer(r *http.Request) bool {
	return (r.Method == http.MethodPut || r.Method == http.MethodGet) && strings.HasSuffix(r.URL.Path, "/receipt")
}

// limitRequests caps the size of the request body, and gives every request but a receipt
// transfer a deadline through its context, which the database calls honour. A body over the cap
// makes the read fail with an *http.MaxBytesError.
func limitRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isReceiptTransfer(r) {
			r.Body = http.MaxBytesReader(w, r.Body, maxReceiptBodyBytes)
			next.ServeHTTP(w, r)

			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

		ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
		defer cancel()

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
