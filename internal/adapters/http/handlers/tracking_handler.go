package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/sawaa/backend/internal/adapters/http/middleware"
	"github.com/sawaa/backend/internal/adapters/http/response"
	"github.com/sawaa/backend/internal/application/tracking"
	"github.com/sawaa/backend/internal/domain/common"
	domaintracking "github.com/sawaa/backend/internal/domain/tracking"
)

// TrackingHandler handles tracking-related HTTP requests
type TrackingHandler struct {
	trackingService *tracking.Service
}

// NewTrackingHandler creates a new tracking handler
func NewTrackingHandler(trackingService *tracking.Service) *TrackingHandler {
	return &TrackingHandler{trackingService: trackingService}
}

// ListTemplates handles listing tracking templates (admin only)
func (h *TrackingHandler) ListTemplates(w http.ResponseWriter, r *http.Request) {
	pagination := common.DefaultPagination()
	if cursor := r.URL.Query().Get("cursor"); cursor != "" {
		pagination.Cursor = cursor
	}

	var filter domaintracking.TemplateFilter
	if active := r.URL.Query().Get("active"); active != "" {
		a := active == "true"
		filter.IsActive = &a
	}
	if name := r.URL.Query().Get("name"); name != "" {
		filter.Name = &name
	}

	result, err := h.trackingService.ListTemplates(r.Context(), filter, pagination)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, response.FromPaginatedResult(result))
}

// GetTemplate handles getting a template by ID (admin only)
func (h *TrackingHandler) GetTemplate(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid template ID")
		return
	}

	template, err := h.trackingService.GetTemplateWithSteps(r.Context(), id)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, template)
}

// CreateTemplate handles creating a new template (admin only)
func (h *TrackingHandler) CreateTemplate(w http.ResponseWriter, r *http.Request) {
	usr := middleware.GetUserFromContext(r.Context())

	var req domaintracking.CreateTemplateInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	template, err := h.trackingService.CreateTemplate(r.Context(), req, usr.ID)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Created(w, template)
}

// CreateNewVersion handles creating a new version of a template (admin only)
func (h *TrackingHandler) CreateNewVersion(w http.ResponseWriter, r *http.Request) {
	usr := middleware.GetUserFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid template ID")
		return
	}

	var req domaintracking.CreateTemplateInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	template, err := h.trackingService.CreateNewVersion(r.Context(), id, req, usr.ID)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Created(w, template)
}

// DeactivateTemplate handles deactivating a template (admin only)
func (h *TrackingHandler) DeactivateTemplate(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid template ID")
		return
	}

	if err := h.trackingService.DeactivateTemplate(r.Context(), id); err != nil {
		response.HandleError(w, err)
		return
	}

	response.NoContent(w)
}

// ApplyTemplateRequest represents apply template request
type ApplyTemplateRequest struct {
	TemplateID uuid.UUID `json:"template_id"`
}

// ApplyTemplateToOrder handles applying a template to an order (admin only)
func (h *TrackingHandler) ApplyTemplateToOrder(w http.ResponseWriter, r *http.Request) {
	orderIDStr := chi.URLParam(r, "orderId")
	orderID, err := uuid.Parse(orderIDStr)
	if err != nil {
		response.BadRequest(w, "Invalid order ID")
		return
	}

	var req ApplyTemplateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	timeline, err := h.trackingService.ApplyTemplateToOrder(r.Context(), orderID, req.TemplateID)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, timeline)
}

// UpdateStepStatus handles updating an order step status (admin only)
func (h *TrackingHandler) UpdateStepStatus(w http.ResponseWriter, r *http.Request) {
	usr := middleware.GetUserFromContext(r.Context())

	stepIDStr := chi.URLParam(r, "stepId")
	stepID, err := uuid.Parse(stepIDStr)
	if err != nil {
		response.BadRequest(w, "Invalid step ID")
		return
	}

	var req domaintracking.UpdateStepStatusInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if err := h.trackingService.UpdateStepStatus(r.Context(), stepID, req.Status, req.Notes, usr.ID); err != nil {
		response.HandleError(w, err)
		return
	}

	response.NoContent(w)
}
