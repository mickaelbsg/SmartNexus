
package auth

import (
	"context"
	"net/http"
	"strings"

	"github.com/SmartNexus/smartnexus-core/backend/internal/pkg/jwt"
	"github.com/SmartNexus/smartnexus-core/backend/internal/platform/web"
)

type contextKey string

const (
	// CtxKeyUserID is the context key for storing the authenticated user ID.
	CtxKeyUserID contextKey = "userID"
)

// Middleware is a struct to hold dependencies for authentication middleware.
type Middleware struct {
	JWTSecret string
}

// NewAuthMiddleware creates a new instance of AuthMiddleware.
func NewAuthMiddleware(jwtSecret string) *Middleware {
	return &Middleware{
		JWTSecret: jwtSecret,
	}
}

// Authenticate is a middleware function to validate JWT tokens.
func (m *Middleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			web.RespondError(w, "missing authorization header", http.StatusUnauthorized)
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			web.RespondError(w, "invalid authorization header format", http.StatusUnauthorized)
			return
		}

		tokenString := parts[1]
		claims, err := jwt.ValidateToken(tokenString, m.JWTSecret)
		if err != nil {
			web.RespondError(w, "invalid or expired token", http.StatusUnauthorized)
			return
		}

		// Store user ID in context
		ctx := context.WithValue(r.Context(), CtxKeyUserID, claims.UserID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
