package middleware

import (
	"context"
	"net/http"
	"strings"

	"scaleurl/internal/auth"
)

// contextKey is an unexported type to avoid context key collisions
type contextKey string

const UserIDKey contextKey = "userID"

// Authenticate is a chi-compatible middleware that:
//  1. Reads the "Authorization: Bearer <token>" header
//  2. Validates the JWT
//  3. Injects the user_id into the request context
//
// If the token is missing or invalid, it responds 401 and halts the chain.
func Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			http.Error(w, "missing or invalid Authorization header", http.StatusUnauthorized)
			return
		}

		tokenStr := strings.TrimPrefix(header, "Bearer ")

		claims, err := auth.ValidateToken(tokenStr)
		if err != nil {
			http.Error(w, "invalid or expired token", http.StatusUnauthorized)
			return
		}

		// Inject user ID into context so handlers can access it
		ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetUserID is a helper to extract the user_id from a request context.
// Returns "" if not set (request came through without auth middleware).
func GetUserID(r *http.Request) string {
	if id, ok := r.Context().Value(UserIDKey).(string); ok {
		return id
	}
	return ""
}
