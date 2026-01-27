package user

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/sawaa/backend/internal/domain/common"
)

// Repository defines the user data access interface
type Repository interface {
	// Create creates a new user
	Create(ctx context.Context, user *User) error

	// GetByID retrieves a user by ID
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)

	// GetByEmail retrieves a user by email
	GetByEmail(ctx context.Context, email string) (*User, error)

	// Update updates a user
	Update(ctx context.Context, user *User) error

	// List retrieves users with pagination and filtering
	List(ctx context.Context, filter UserFilter, pagination common.Pagination) (*common.PaginatedResult[User], error)

	// EmailExists checks if email is already registered
	EmailExists(ctx context.Context, email string) (bool, error)

	// SaveRefreshToken stores a refresh token
	SaveRefreshToken(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) error

	// GetRefreshToken retrieves a refresh token by hash
	GetRefreshToken(ctx context.Context, tokenHash string) (*RefreshToken, error)

	// RevokeRefreshToken invalidates a refresh token
	RevokeRefreshToken(ctx context.Context, tokenHash string) error

	// RevokeAllUserTokens invalidates all tokens for a user
	RevokeAllUserTokens(ctx context.Context, userID uuid.UUID) error
}
