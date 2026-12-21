package server

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"strings"
)

// requireBearerToken rejects requests that do not carry the expected bearer token.
// An empty token disables the check.
func requireBearerToken(token string, next http.Handler) http.Handler {
	if token == "" {
		return next
	}

	// Compare fixed-size hashes so that the comparison does not leak the token length.
	expected := sha256.Sum256([]byte(token))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		scheme, credentials, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		actual := sha256.Sum256([]byte(credentials))

		if !strings.EqualFold(scheme, "Bearer") || subtle.ConstantTimeCompare(actual[:], expected[:]) != 1 {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "Unauthorized", http.StatusUnauthorized)

			return
		}

		next.ServeHTTP(w, r)
	})
}
