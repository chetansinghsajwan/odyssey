package server

import (
	"net/http"
	"slices"
	"strconv"
	"time"
)

// corsMethods and corsHeaders are what a browser page from an allowed origin may use. The API
// signs in with a bearer token and not a cookie, so credentials are never allowed and the answer
// is never a wildcard.
const (
	corsMethods = "GET, POST, PUT, PATCH, DELETE, OPTIONS"
	corsHeaders = "Authorization, Content-Type"
)

// corsMaxAge is how long a browser may reuse a preflight answer.
const corsMaxAge = 10 * time.Minute

// withCORS lets the browser pages of the allowed origins call the API. It answers a preflight
// request itself, and adds the Access-Control headers to the other requests of an allowed origin.
// A request from any other origin is passed on without the headers, so the browser blocks it.
func withCORS(allowed []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		w.Header().Add("Vary", "Origin")

		if origin == "" || !slices.Contains(allowed, origin) {
			next.ServeHTTP(w, r)

			return
		}

		w.Header().Set("Access-Control-Allow-Origin", origin)

		isPreflight := r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != ""
		if isPreflight {
			w.Header().Add("Vary", "Access-Control-Request-Method, Access-Control-Request-Headers")
			w.Header().Set("Access-Control-Allow-Methods", corsMethods)
			w.Header().Set("Access-Control-Allow-Headers", corsHeaders)
			w.Header().Set("Access-Control-Max-Age", strconv.Itoa(int(corsMaxAge.Seconds())))
			w.WriteHeader(http.StatusNoContent)

			return
		}

		next.ServeHTTP(w, r)
	})
}
