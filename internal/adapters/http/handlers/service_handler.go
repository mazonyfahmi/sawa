package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/sawaa/backend/internal/adapters/http/middleware"
	"github.com/sawaa/backend/internal/adapters/http/response"
	"github.com/sawaa/backend/internal/application/service"
	"github.com/sawaa/backend/internal/domain/common"
	domainservice "github.com/sawaa/backend/internal/domain/service"
)

// ServiceHandler handles service-related HTTP requests
type ServiceHandler struct {
	serviceService *service.Service
}

// NewServiceHandler creates a new service handler
func NewServiceHandler(serviceService *service.Service) *ServiceHandler {
	return &ServiceHandler{serviceService: serviceService}
}

// List handles listing services
func (h *ServiceHandler) List(w http.ResponseWriter, r *http.Request) {
	pagination := common.DefaultPagination()
	if cursor := r.URL.Query().Get("cursor"); cursor != "" {
		pagination.Cursor = cursor
	}

	// Parse filter
	var filter domainservice.ServiceFilter
	if active := r.URL.Query().Get("active"); active != "" {
		a := active == "true"
		filter.Active = &a
	}
	if country := r.URL.Query().Get("country"); country != "" {
		filter.Country = &country
	}
	if visaType := r.URL.Query().Get("visa_type"); visaType != "" {
		filter.VisaType = &visaType
	}
	if search := r.URL.Query().Get("search"); search != "" {
		filter.Search = &search
	}

	result, err := h.serviceService.List(r.Context(), filter, pagination)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, response.FromPaginatedResult(result))
}

// GetByID handles getting a service by ID
func (h *ServiceHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid service ID")
		return
	}

	svc, err := h.serviceService.GetByID(r.Context(), id)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, svc)
}

// CreateRequest represents the create service request body
type CreateServiceRequest struct {
	Title        string   `json:"title"`
	Country      string   `json:"country"`
	VisaType     string   `json:"visa_type"`
	PriceSDG     float64  `json:"price_sdg"`
	Description  string   `json:"description"`
	Requirements []string `json:"requirements"`
	Active       *bool    `json:"active"`
}

// Create handles creating a new service
func (h *ServiceHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateServiceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	usr := middleware.GetUserFromContext(r.Context())

	input := domainservice.CreateServiceInput{
		Title:        req.Title,
		Country:      req.Country,
		VisaType:     req.VisaType,
		PriceSDG:     req.PriceSDG,
		Description:  req.Description,
		Requirements: req.Requirements,
		Active:       req.Active,
	}

	svc, err := h.serviceService.Create(r.Context(), input, usr.ID)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Created(w, svc)
}

// UpdateRequest represents the update service request body
type UpdateServiceRequest struct {
	Title        *string   `json:"title"`
	Country      *string   `json:"country"`
	VisaType     *string   `json:"visa_type"`
	PriceSDG     *float64  `json:"price_sdg"`
	Description  *string   `json:"description"`
	Requirements *[]string `json:"requirements"`
	Active       *bool     `json:"active"`
}

// Update handles updating a service
func (h *ServiceHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid service ID")
		return
	}

	var req UpdateServiceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	usr := middleware.GetUserFromContext(r.Context())

	input := domainservice.UpdateServiceInput{
		Title:        req.Title,
		Country:      req.Country,
		VisaType:     req.VisaType,
		PriceSDG:     req.PriceSDG,
		Description:  req.Description,
		Requirements: req.Requirements,
		Active:       req.Active,
	}

	svc, err := h.serviceService.Update(r.Context(), id, input, usr.ID)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, svc)
}

// Delete handles deleting a service
func (h *ServiceHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid service ID")
		return
	}

	usr := middleware.GetUserFromContext(r.Context())

	if err := h.serviceService.Delete(r.Context(), id, usr.ID); err != nil {
		response.HandleError(w, err)
		return
	}

	response.NoContent(w)
}

// UploadImageRequest represents presigned URL request
type UploadImageRequest struct {
	FileName    string `json:"file_name"`
	ContentType string `json:"content_type"`
	FileSize    int    `json:"file_size"`
}

// UploadImage generates a presigned URL for image upload
func (h *ServiceHandler) UploadImage(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid service ID")
		return
	}

	var req UploadImageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	usr := middleware.GetUserFromContext(r.Context())

	result, err := h.serviceService.GenerateImageUploadURL(r.Context(), id, req.FileName, req.ContentType, req.FileSize, usr.ID)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, result)
}

// DeleteImage handles deleting a service image
func (h *ServiceHandler) DeleteImage(w http.ResponseWriter, r *http.Request) {
	serviceIDStr := chi.URLParam(r, "id")
	serviceID, err := uuid.Parse(serviceIDStr)
	if err != nil {
		response.BadRequest(w, "Invalid service ID")
		return
	}

	imageIDStr := chi.URLParam(r, "imageId")
	imageID, err := uuid.Parse(imageIDStr)
	if err != nil {
		response.BadRequest(w, "Invalid image ID")
		return
	}

	usr := middleware.GetUserFromContext(r.Context())

	if err := h.serviceService.DeleteImage(r.Context(), serviceID, imageID, usr.ID); err != nil {
		response.HandleError(w, err)
		return
	}

	response.NoContent(w)
}
