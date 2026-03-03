package middleware

import (
	"context"
	"net/http"
	"strings"

	"firebase.google.com/go/v4/auth"
)

// contextKey is an unexported type for context keys in this package.
type contextKey string

// UserKey is the context key for storing the authenticated user.
const UserKey contextKey = "user"

// AuthenticatedUser holds the identity of the authenticated Firebase user.
type AuthenticatedUser struct {
	UID   string
	Email string
}

// Authenticate returns middleware that validates Firebase ID tokens.
func Authenticate(authClient *auth.Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				respondAuthError(w, http.StatusUnauthorized, "missing authorization header")
				return
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				respondAuthError(w, http.StatusUnauthorized, "invalid authorization header format")
				return
			}

			token, err := authClient.VerifyIDToken(r.Context(), parts[1])
			if err != nil {
				respondAuthError(w, http.StatusUnauthorized, "invalid or expired token")
				return
			}

			user := &AuthenticatedUser{
				UID:   token.UID,
				Email: emailFromToken(token),
			}

			ctx := context.WithValue(r.Context(), UserKey, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetUser retrieves the authenticated user from the request context.
func GetUser(ctx context.Context) (*AuthenticatedUser, bool) {
	user, ok := ctx.Value(UserKey).(*AuthenticatedUser)
	return user, ok
}

func emailFromToken(token *auth.Token) string {
	if email, ok := token.Claims["email"].(string); ok {
		return email
	}
	return ""
}

func respondAuthError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write([]byte(`{"error":"` + msg + `"}`))
}
