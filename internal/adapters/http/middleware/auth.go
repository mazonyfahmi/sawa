package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/sawaa/backend/internal/adapters/http/response"
	"github.com/sawaa/backend/internal/application/auth"
	"github.com/sawaa/backend/internal/domain/user"
	"github.com/sawaa/backend/internal/infrastructure/config"
)

type userContextKey string

const UserContextKey userContextKey = "user"

// AuthMiddleware handles JWT authentication
type AuthMiddleware struct {
	authService *auth.Service
	jwtConfig   config.JWTConfig
}

// NewAuthMiddleware creates a new auth middleware
func NewAuthMiddleware(authService *auth.Service, jwtConfig config.JWTConfig) *AuthMiddleware {
	return &AuthMiddleware{
		authService: authService,
		jwtConfig:   jwtConfig,
	}
}

// Authenticate middleware validates JWT and adds user to context
func (m *AuthMiddleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get token from Authorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			response.Unauthorized(w, "Missing authorization header")
			return
		}

		// Extract Bearer token
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			response.Unauthorized(w, "Invalid authorization header format")
			return
		}
		token := parts[1]

		// Validate token and get user
		usr, err := m.authService.ValidateAccessToken(r.Context(), token)
		if err != nil {
			response.Unauthorized(w, "Invalid or expired token")
			return
		}

		// Add user to context
		ctx := context.WithValue(r.Context(), UserContextKey, usr)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireAdmin middleware ensures user has admin role
func (m *AuthMiddleware) RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		usr := GetUserFromContext(r.Context())
		if usr == nil {
			response.Unauthorized(w, "Authentication required")
			return
		}

		if !usr.IsAdmin() {
			response.Forbidden(w, "Admin access required")
			return
		}

		next.ServeHTTP(w, r)
	})
}

// OptionalAuth middleware adds user to context if token is valid, but doesn't require it
func (m *AuthMiddleware) OptionalAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			next.ServeHTTP(w, r)
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			next.ServeHTTP(w, r)
			return
		}
		token := parts[1]

		usr, err := m.authService.ValidateAccessToken(r.Context(), token)
		if err == nil && usr != nil {
			ctx := context.WithValue(r.Context(), UserContextKey, usr)
			r = r.WithContext(ctx)
		}

		next.ServeHTTP(w, r)
	})
}

// GetUserFromContext extracts user from context
func GetUserFromContext(ctx context.Context) *user.User {
	if usr, ok := ctx.Value(UserContextKey).(*user.User); ok {
		return usr
	}
	return nil
}

// GetUserIDFromContext extracts user ID from context
func GetUserIDFromContext(ctx context.Context) *uuid.UUID {
	usr := GetUserFromContext(ctx)
	if usr != nil {
		return &usr.ID
	}
	return nil
}
