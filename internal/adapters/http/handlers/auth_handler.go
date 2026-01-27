package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/sawaa/backend/internal/adapters/http/middleware"
	"github.com/sawaa/backend/internal/adapters/http/response"
	"github.com/sawaa/backend/internal/application/auth"
	"github.com/sawaa/backend/internal/domain/common"
	"github.com/sawaa/backend/internal/domain/user"
)

// AuthHandler handles authentication-related HTTP requests
type AuthHandler struct {
	authService *auth.Service
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(authService *auth.Service) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// RegisterRequest represents the registration request body
type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

// Register handles user registration
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	input := user.CreateUserInput{
		Name:     req.Name,
		Email:    req.Email,
		Phone:    req.Phone,
		Password: req.Password,
	}

	tokens, err := h.authService.Register(r.Context(), input)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Created(w, tokens)
}

// LoginRequest represents the login request body
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Login handles user login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	input := user.LoginInput{
		Email:    req.Email,
		Password: req.Password,
	}

	tokens, err := h.authService.Login(r.Context(), input)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, tokens)
}

// RefreshTokenRequest represents the refresh token request body
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// RefreshToken handles token refresh
func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var req RefreshTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	tokens, err := h.authService.RefreshAccessToken(r.Context(), req.RefreshToken)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, tokens)
}

// Logout handles user logout
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// Get current user from context
	usr := middleware.GetUserFromContext(r.Context())
	if usr == nil {
		response.Unauthorized(w, "Not authenticated")
		return
	}

	// Revoke all refresh tokens for user
	if err := h.authService.Logout(r.Context(), usr.ID); err != nil {
		response.HandleError(w, err)
		return
	}

	response.NoContent(w)
}

// Me returns the current user's profile
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	usr := middleware.GetUserFromContext(r.Context())
	if usr == nil {
		response.Unauthorized(w, "Not authenticated")
		return
	}

	response.Success(w, usr)
}

// ListUsers handles listing users (admin only)
func (h *AuthHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	// Parse pagination from query params
	pagination := common.DefaultPagination()
	if cursor := r.URL.Query().Get("cursor"); cursor != "" {
		pagination.Cursor = cursor
	}
	if limit := r.URL.Query().Get("limit"); limit != "" {
		// Parse limit (simplified)
		pagination.Limit = 20
	}

	// Parse filter
	var filter user.UserFilter
	if role := r.URL.Query().Get("role"); role != "" {
		r := user.Role(role)
		filter.Role = &r
	}
	if search := r.URL.Query().Get("search"); search != "" {
		filter.Search = &search
	}

	result, err := h.authService.ListUsers(r.Context(), filter, pagination)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, response.FromPaginatedResult(result))
}
