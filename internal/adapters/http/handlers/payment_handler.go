package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/sawaa/backend/internal/adapters/http/middleware"
	"github.com/sawaa/backend/internal/adapters/http/response"
	"github.com/sawaa/backend/internal/application/payment"
	"github.com/sawaa/backend/internal/domain/common"
	domainpayment "github.com/sawaa/backend/internal/domain/payment"
)

// PaymentHandler handles payment-related HTTP requests
type PaymentHandler struct {
	paymentService *payment.Service
}

// NewPaymentHandler creates a new payment handler
func NewPaymentHandler(paymentService *payment.Service) *PaymentHandler {
	return &PaymentHandler{paymentService: paymentService}
}

// UploadReceiptRequest represents receipt upload request
type UploadReceiptRequest struct {
	OrderID        uuid.UUID `json:"order_id"`
	IdempotencyKey string    `json:"idempotency_key"`
	AmountSDG      float64   `json:"amount_sdg"`
	FileName       string    `json:"file_name"`
	ContentType    string    `json:"content_type"`
	FileSize       int       `json:"file_size"`
}

// UploadReceipt generates a presigned URL for receipt upload
func (h *PaymentHandler) UploadReceipt(w http.ResponseWriter, r *http.Request) {
	usr := middleware.GetUserFromContext(r.Context())

	var req UploadReceiptRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	input := domainpayment.UploadReceiptInput{
		OrderID:        req.OrderID,
		IdempotencyKey: req.IdempotencyKey,
		AmountSDG:      req.AmountSDG,
		FileName:       req.FileName,
		ContentType:    req.ContentType,
		FileSize:       req.FileSize,
	}

	result, err := h.paymentService.GenerateReceiptUploadURL(r.Context(), input, usr.ID)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, result)
}

// GetReceipt handles getting a receipt by ID
func (h *PaymentHandler) GetReceipt(w http.ResponseWriter, r *http.Request) {
	usr := middleware.GetUserFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid receipt ID")
		return
	}

	receipt, err := h.paymentService.GetReceipt(r.Context(), id, usr.ID, usr.IsAdmin())
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, receipt)
}

// ListReceiptsByOrder handles listing receipts for an order
func (h *PaymentHandler) ListReceiptsByOrder(w http.ResponseWriter, r *http.Request) {
	usr := middleware.GetUserFromContext(r.Context())

	orderIDStr := chi.URLParam(r, "orderId")
	orderID, err := uuid.Parse(orderIDStr)
	if err != nil {
		response.BadRequest(w, "Invalid order ID")
		return
	}

	receipts, err := h.paymentService.ListReceiptsByOrder(r.Context(), orderID, usr.ID, usr.IsAdmin())
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, receipts)
}

// ListPendingReceipts handles listing pending receipts (admin only)
func (h *PaymentHandler) ListPendingReceipts(w http.ResponseWriter, r *http.Request) {
	pagination := common.DefaultPagination()
	if cursor := r.URL.Query().Get("cursor"); cursor != "" {
		pagination.Cursor = cursor
	}

	result, err := h.paymentService.ListPendingReceipts(r.Context(), pagination)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, response.FromPaginatedResult(result))
}

// ApproveReceiptRequest represents approval request
type ApproveReceiptRequest struct {
	CreditToWallet bool       `json:"credit_to_wallet"`
	ApplyToOrderID *uuid.UUID `json:"apply_to_order_id"`
}

// ApproveReceipt handles approving a receipt (admin only)
func (h *PaymentHandler) ApproveReceipt(w http.ResponseWriter, r *http.Request) {
	usr := middleware.GetUserFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid receipt ID")
		return
	}

	var req ApproveReceiptRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	input := domainpayment.ApproveReceiptInput{
		ReceiptID:      id,
		CreditToWallet: req.CreditToWallet,
		ApplyToOrderID: req.ApplyToOrderID,
	}

	receipt, err := h.paymentService.ApproveReceipt(r.Context(), input, usr.ID)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, receipt)
}

// RejectReceiptRequest represents rejection request
type RejectReceiptRequest struct {
	Reason string `json:"reason"`
}

// RejectReceipt handles rejecting a receipt (admin only)
func (h *PaymentHandler) RejectReceipt(w http.ResponseWriter, r *http.Request) {
	usr := middleware.GetUserFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid receipt ID")
		return
	}

	var req RejectReceiptRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	input := domainpayment.RejectReceiptInput{
		ReceiptID: id,
		Reason:    req.Reason,
	}

	receipt, err := h.paymentService.RejectReceipt(r.Context(), input, usr.ID)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, receipt)
}
