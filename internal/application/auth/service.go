package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"

	"github.com/sawaa/backend/internal/domain/audit"
	"github.com/sawaa/backend/internal/domain/common"
	"github.com/sawaa/backend/internal/domain/user"
	"github.com/sawaa/backend/internal/infrastructure/config"
)

// Service handles authentication logic
type Service struct {
	userRepo  user.Repository
	auditRepo audit.Repository
	jwtConfig config.JWTConfig
}

// NewService creates a new auth service
func NewService(userRepo user.Repository, auditRepo audit.Repository, jwtConfig config.JWTConfig) *Service {
	return &Service{
		userRepo:  userRepo,
		auditRepo: auditRepo,
		jwtConfig: jwtConfig,
	}
}

// Register creates a new user and returns auth tokens
func (s *Service) Register(ctx context.Context, input user.CreateUserInput) (*user.AuthTokens, error) {
	// Check if email exists
	exists, err := s.userRepo.EmailExists(ctx, input.Email)
	if err != nil {
		return nil, common.NewInternalError(err)
	}
	if exists {
		return nil, common.NewConflictError("Email already registered")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, common.NewInternalError(err)
	}

	// Create user
	newUser := &user.User{
		ID:           uuid.New(),
		Name:         input.Name,
		Email:        input.Email,
		Phone:        input.Phone,
		PasswordHash: string(hashedPassword),
		Role:         user.RoleUser,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.userRepo.Create(ctx, newUser); err != nil {
		return nil, common.NewInternalError(err)
	}

	// Generate tokens
	tokens, err := s.generateTokens(ctx, newUser)
	if err != nil {
		return nil, err
	}

	// Audit log
	s.logAudit(ctx, &newUser.ID, audit.ActionCreate, audit.EntityUser, &newUser.ID, nil, newUser)

	return tokens, nil
}

// Login authenticates a user and returns auth tokens
func (s *Service) Login(ctx context.Context, input user.LoginInput) (*user.AuthTokens, error) {
	// Get user by email
	usr, err := s.userRepo.GetByEmail(ctx, input.Email)
	if err != nil {
		s.logAudit(ctx, nil, audit.ActionLoginFailed, audit.EntityUser, nil, input.Email, nil)
		return nil, common.NewUnauthorizedError("Invalid email or password")
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(usr.PasswordHash), []byte(input.Password)); err != nil {
		s.logAudit(ctx, &usr.ID, audit.ActionLoginFailed, audit.EntityUser, &usr.ID, nil, nil)
		return nil, common.NewUnauthorizedError("Invalid email or password")
	}

	// Generate tokens
	tokens, err := s.generateTokens(ctx, usr)
	if err != nil {
		return nil, err
	}

	// Audit log
	s.logAudit(ctx, &usr.ID, audit.ActionLogin, audit.EntityUser, &usr.ID, nil, nil)

	return tokens, nil
}

// ValidateAccessToken validates an access token and returns the user
func (s *Service) ValidateAccessToken(ctx context.Context, tokenString string) (*user.User, error) {
	// Parse token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, common.NewUnauthorizedError("Invalid token signing method")
		}
		return []byte(s.jwtConfig.SecretKey), nil
	})

	if err != nil || !token.Valid {
		return nil, common.NewUnauthorizedError("Invalid or expired token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, common.NewUnauthorizedError("Invalid token claims")
	}

	// Check token type
	if claims["type"] != "access" {
		return nil, common.NewUnauthorizedError("Invalid token type")
	}

	// Get user ID
	userIDStr, ok := claims["sub"].(string)
	if !ok {
		return nil, common.NewUnauthorizedError("Invalid token subject")
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, common.NewUnauthorizedError("Invalid user ID in token")
	}

	// Get user
	usr, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, common.NewUnauthorizedError("User not found")
	}

	return usr, nil
}

// RefreshAccessToken generates a new access token using a refresh token
func (s *Service) RefreshAccessToken(ctx context.Context, refreshToken string) (*user.AuthTokens, error) {
	// Hash the token for lookup
	tokenHash := hashToken(refreshToken)

	// Get stored token
	storedToken, err := s.userRepo.GetRefreshToken(ctx, tokenHash)
	if err != nil {
		return nil, common.NewUnauthorizedError("Invalid refresh token")
	}

	if storedToken.RevokedAt != nil {
		return nil, common.NewUnauthorizedError("Refresh token has been revoked")
	}

	// Get user
	usr, err := s.userRepo.GetByID(ctx, storedToken.UserID)
	if err != nil {
		return nil, common.NewUnauthorizedError("User not found")
	}

	// Generate new tokens
	tokens, err := s.generateTokens(ctx, usr)
	if err != nil {
		return nil, err
	}

	// Revoke old refresh token
	if err := s.userRepo.RevokeRefreshToken(ctx, tokenHash); err != nil {
		log.Warn().Err(err).Msg("Failed to revoke old refresh token")
	}

	return tokens, nil
}

// Logout revokes all refresh tokens for a user
func (s *Service) Logout(ctx context.Context, userID uuid.UUID) error {
	if err := s.userRepo.RevokeAllUserTokens(ctx, userID); err != nil {
		return common.NewInternalError(err)
	}

	s.logAudit(ctx, &userID, audit.ActionLogout, audit.EntityUser, &userID, nil, nil)
	return nil
}

// ListUsers lists users with pagination
func (s *Service) ListUsers(ctx context.Context, filter user.UserFilter, pagination common.Pagination) (*common.PaginatedResult[user.User], error) {
	return s.userRepo.List(ctx, filter, pagination)
}

// generateTokens creates access and refresh tokens
func (s *Service) generateTokens(ctx context.Context, usr *user.User) (*user.AuthTokens, error) {
	now := time.Now()
	accessExpiry := now.Add(s.jwtConfig.AccessTokenExpiry)
	refreshExpiry := now.Add(s.jwtConfig.RefreshTokenExpiry)

	// Access token
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":  usr.ID.String(),
		"role": usr.Role,
		"type": "access",
		"iat":  now.Unix(),
		"exp":  accessExpiry.Unix(),
		"iss":  s.jwtConfig.Issuer,
	})

	accessTokenString, err := accessToken.SignedString([]byte(s.jwtConfig.SecretKey))
	if err != nil {
		return nil, common.NewInternalError(err)
	}

	// Refresh token (opaque)
	refreshTokenString := uuid.New().String() + uuid.New().String()
	refreshTokenHash := hashToken(refreshTokenString)

	// Store refresh token
	if err := s.userRepo.SaveRefreshToken(ctx, usr.ID, refreshTokenHash, refreshExpiry); err != nil {
		return nil, common.NewInternalError(err)
	}

	return &user.AuthTokens{
		AccessToken:  accessTokenString,
		RefreshToken: refreshTokenString,
		ExpiresAt:    accessExpiry,
	}, nil
}

func hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func (s *Service) logAudit(ctx context.Context, userID *uuid.UUID, action, entityType string, entityID *uuid.UUID, oldValues, newValues any) {
	logEntry := &audit.Log{
		ID:         uuid.New(),
		UserID:     userID,
		Action:     action,
		EntityType: entityType,
		EntityID:   entityID,
		OldValues:  oldValues,
		NewValues:  newValues,
		CreatedAt:  time.Now(),
	}

	if err := s.auditRepo.Create(ctx, logEntry); err != nil {
		log.Warn().Err(err).Msg("Failed to create audit log")
	}
}
