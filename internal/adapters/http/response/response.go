package response

import (
	"encoding/json"
	"net/http"

	"github.com/sawaa/backend/internal/domain/common"
)

// JSON sends a JSON response with the given status code
func JSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		if err := json.NewEncoder(w).Encode(data); err != nil {
			// Log the error but don't panic since headers are already sent
			// In production, you'd want to log this properly
			http.Error(w, "Failed to encode JSON response", http.StatusInternalServerError)
		}
	}
}

// Success sends a successful JSON response
func Success(w http.ResponseWriter, data any) {
	JSON(w, http.StatusOK, data)
}

// Created sends a 201 Created response
func Created(w http.ResponseWriter, data any) {
	JSON(w, http.StatusCreated, data)
}

// NoContent sends a 204 No Content response
func NoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

// ErrorResponse represents a standardized error response
type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

// Error sends an error response
func Error(w http.ResponseWriter, status int, code, message string) {
	JSON(w, status, ErrorResponse{
		Code:    code,
		Message: message,
	})
}

// ErrorWithDetails sends an error response with additional details
func ErrorWithDetails(w http.ResponseWriter, status int, code, message string, details any) {
	JSON(w, status, ErrorResponse{
		Code:    code,
		Message: message,
		Details: details,
	})
}

// AppError sends an error response from an AppError
func AppError(w http.ResponseWriter, err *common.AppError) {
	JSON(w, err.HTTPStatus, ErrorResponse{
		Code:    err.Code,
		Message: err.Message,
		Details: err.Details,
	})
}

// HandleError handles any error and sends appropriate response
func HandleError(w http.ResponseWriter, err error) {
	appErr := common.GetAppError(err)
	AppError(w, appErr)
}

// BadRequest sends a 400 Bad Request response
func BadRequest(w http.ResponseWriter, message string) {
	Error(w, http.StatusBadRequest, common.ErrCodeBadRequest, message)
}

// Unauthorized sends a 401 Unauthorized response
func Unauthorized(w http.ResponseWriter, message string) {
	Error(w, http.StatusUnauthorized, common.ErrCodeUnauthorized, message)
}

// Forbidden sends a 403 Forbidden response
func Forbidden(w http.ResponseWriter, message string) {
	Error(w, http.StatusForbidden, common.ErrCodeForbidden, message)
}

// NotFound sends a 404 Not Found response
func NotFound(w http.ResponseWriter, resource string) {
	Error(w, http.StatusNotFound, common.ErrCodeNotFound, resource+" not found")
}

// Conflict sends a 409 Conflict response
func Conflict(w http.ResponseWriter, message string) {
	Error(w, http.StatusConflict, common.ErrCodeConflict, message)
}

// InternalError sends a 500 Internal Server Error response
func InternalError(w http.ResponseWriter) {
	Error(w, http.StatusInternalServerError, common.ErrCodeInternal, "An internal error occurred")
}

// ValidationError sends a 400 response with validation errors
func ValidationError(w http.ResponseWriter, errors map[string]string) {
	ErrorWithDetails(w, http.StatusBadRequest, common.ErrCodeValidation, "Validation failed", errors)
}

// PaginatedResponse wraps paginated data for API response
type PaginatedResponse[T any] struct {
	Items      []T     `json:"items"`
	NextCursor *string `json:"next_cursor,omitempty"`
	PrevCursor *string `json:"prev_cursor,omitempty"`
	HasMore    bool    `json:"has_more"`
	Total      *int64  `json:"total,omitempty"`
}

// FromPaginatedResult converts domain result to API response
func FromPaginatedResult[T any](result *common.PaginatedResult[T]) PaginatedResponse[T] {
	return PaginatedResponse[T]{
		Items:      result.Items,
		NextCursor: result.NextCursor,
		PrevCursor: result.PrevCursor,
		HasMore:    result.HasMore,
		Total:      result.Total,
	}
}
