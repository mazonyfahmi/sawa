package handlers

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/sawaa/backend/internal/adapters/http/response"
	"github.com/sawaa/backend/internal/domain/common"
	"github.com/sawaa/backend/internal/domain/ocr"
)

// OCRHandler handles OCR requests
type OCRHandler struct {
	ocrProvider ocr.Provider
}

// NewOCRHandler creates a new OCR handler
func NewOCRHandler(provider ocr.Provider) *OCRHandler {
	return &OCRHandler{
		ocrProvider: provider,
	}
}

// ExtractPassport handles passport extraction requests
// POST /api/v1/ocr/passport
func (h *OCRHandler) ExtractPassport(w http.ResponseWriter, r *http.Request) {
	// Parse multipart form (max 10MB)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		response.BadRequest(w, "File too large or invalid multipart form")
		return
	}

	file, header, err := r.FormFile("image")
	if err != nil {
		response.BadRequest(w, "Missing 'image' file field")
		return
	}
	defer file.Close()

	// Validate content type
	mimeType := header.Header.Get("Content-Type")
	if !strings.HasPrefix(mimeType, "image/") {
		response.BadRequest(w, "Invalid file type. Only images are allowed.")
		return
	}

	// Call OCR provider
	result, err := h.ocrProvider.ExtractPassportData(r.Context(), file, mimeType)
	if err != nil {
		// Log error internally?
		response.Error(w, http.StatusInternalServerError, common.ErrCodeInternal, fmt.Sprintf("OCR extraction failed: %v", err))
		return
	}

	response.JSON(w, http.StatusOK, result)
}
