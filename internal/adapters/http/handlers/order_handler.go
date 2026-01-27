package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/sawaa/backend/internal/adapters/http/middleware"
	"github.com/sawaa/backend/internal/adapters/http/response"
	"github.com/sawaa/backend/internal/application/order"
	"github.com/sawaa/backend/internal/domain/common"
	domainorder "github.com/sawaa/backend/internal/domain/order"
)

// OrderHandler handles order-related HTTP requests
type OrderHandler struct {
	orderService *order.Service
}

// NewOrderHandler creates a new order handler
func NewOrderHandler(orderService *order.Service) *OrderHandler {
	return &OrderHandler{orderService: orderService}
}

// List handles listing orders
func (h *OrderHandler) List(w http.ResponseWriter, r *http.Request) {
	usr := middleware.GetUserFromContext(r.Context())
	pagination := common.DefaultPagination()
	if cursor := r.URL.Query().Get("cursor"); cursor != "" {
		pagination.Cursor = cursor
	}

	// Build filter
	var filter domainorder.OrderFilter

	// Non-admin users can only see their own orders
	if !usr.IsAdmin() {
		filter.UserID = &usr.ID
	} else {
		// Admin can filter by user
		if userIDStr := r.URL.Query().Get("user_id"); userIDStr != "" {
			if userID, err := uuid.Parse(userIDStr); err == nil {
				filter.UserID = &userID
			}
		}
	}

	// Status filter
	if status := r.URL.Query().Get("status"); status != "" {
		s := domainorder.Status(status)
		filter.Status = &s
	}

	// Service filter
	if serviceIDStr := r.URL.Query().Get("service_id"); serviceIDStr != "" {
		if serviceID, err := uuid.Parse(serviceIDStr); err == nil {
			filter.ServiceID = &serviceID
		}
	}

	// Search
	if search := r.URL.Query().Get("search"); search != "" {
		filter.Search = &search
	}

	result, err := h.orderService.List(r.Context(), filter, pagination)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, response.FromPaginatedResult(result))
}

// GetByID handles getting an order by ID
func (h *OrderHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	usr := middleware.GetUserFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid order ID")
		return
	}

	ord, err := h.orderService.GetByID(r.Context(), id)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	// Check ownership (non-admin can only view their own orders)
	if !usr.IsAdmin() && ord.UserID != usr.ID {
		response.Forbidden(w, "Access denied")
		return
	}

	response.Success(w, ord)
}

// CreateOrderRequest represents the create order request body
type CreateOrderRequest struct {
	ServiceID uuid.UUID                         `json:"service_id"`
	Notes     string                            `json:"notes"`
	Travelers []domainorder.CreateTravelerInput `json:"travelers"`
}

// Create handles creating a new order
func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	usr := middleware.GetUserFromContext(r.Context())

	var req CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	input := domainorder.CreateOrderInput{
		ServiceID: req.ServiceID,
		Notes:     req.Notes,
		Travelers: req.Travelers,
	}

	ord, err := h.orderService.Create(r.Context(), usr.ID, input)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Created(w, ord)
}

// Submit handles submitting an order (transitions from DRAFT to SUBMITTED -> PAYMENT_REQUIRED)
func (h *OrderHandler) Submit(w http.ResponseWriter, r *http.Request) {
	usr := middleware.GetUserFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid order ID")
		return
	}

	ord, err := h.orderService.Submit(r.Context(), id, usr.ID)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, ord)
}

// GetTimeline handles getting order timeline/tracking
func (h *OrderHandler) GetTimeline(w http.ResponseWriter, r *http.Request) {
	usr := middleware.GetUserFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid order ID")
		return
	}

	// Verify ownership
	ord, err := h.orderService.GetByID(r.Context(), id)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	if !usr.IsAdmin() && ord.UserID != usr.ID {
		response.Forbidden(w, "Access denied")
		return
	}

	timeline, err := h.orderService.GetTimeline(r.Context(), id)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, timeline)
}

// UploadDocumentRequest represents document upload request
type UploadDocumentRequest struct {
	TravelerID  *uuid.UUID                   `json:"traveler_id"`
	Category    domainorder.DocumentCategory `json:"category"`
	FileName    string                       `json:"file_name"`
	ContentType string                       `json:"content_type"`
	FileSize    int                          `json:"file_size"`
}

// UploadDocument generates a presigned URL for document upload
func (h *OrderHandler) UploadDocument(w http.ResponseWriter, r *http.Request) {
	usr := middleware.GetUserFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid order ID")
		return
	}

	var req UploadDocumentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	result, err := h.orderService.GenerateDocumentUploadURL(r.Context(), id, usr.ID, req.TravelerID, req.Category, req.FileName, req.ContentType, req.FileSize)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, result)
}

// ListDocuments handles listing documents for an order
func (h *OrderHandler) ListDocuments(w http.ResponseWriter, r *http.Request) {
	usr := middleware.GetUserFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid order ID")
		return
	}

	// Verify ownership
	ord, err := h.orderService.GetByID(r.Context(), id)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	if !usr.IsAdmin() && ord.UserID != usr.ID {
		response.Forbidden(w, "Access denied")
		return
	}

	documents, err := h.orderService.GetDocuments(r.Context(), id)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, documents)
}

// UpdateStatusRequest represents status update request
type UpdateStatusRequest struct {
	Status domainorder.Status `json:"status"`
	Notes  string             `json:"notes"`
}

// UpdateStatus handles updating order status (admin only)
func (h *OrderHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	usr := middleware.GetUserFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid order ID")
		return
	}

	var req UpdateStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	ord, err := h.orderService.UpdateStatus(r.Context(), id, req.Status, req.Notes, usr.ID)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, ord)
}

// UpdateAdminNotesRequest represents admin notes update request
type UpdateAdminNotesRequest struct {
	Notes string `json:"notes"`
}

// UpdateAdminNotes handles updating order admin notes
func (h *OrderHandler) UpdateAdminNotes(w http.ResponseWriter, r *http.Request) {
	usr := middleware.GetUserFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid order ID")
		return
	}

	var req UpdateAdminNotesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	ord, err := h.orderService.UpdateAdminNotes(r.Context(), id, req.Notes, usr.ID)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, ord)
}
