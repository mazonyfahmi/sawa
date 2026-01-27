package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/sawaa/backend/internal/adapters/http/middleware"
	"github.com/sawaa/backend/internal/adapters/http/response"
	"github.com/sawaa/backend/internal/application/wallet"
	"github.com/sawaa/backend/internal/domain/common"
	domainwallet "github.com/sawaa/backend/internal/domain/wallet"
)

// WalletHandler handles wallet-related HTTP requests
type WalletHandler struct {
	walletService *wallet.Service
}

// NewWalletHandler creates a new wallet handler
func NewWalletHandler(walletService *wallet.Service) *WalletHandler {
	return &WalletHandler{walletService: walletService}
}

// GetBalance handles getting user's wallet balance
func (h *WalletHandler) GetBalance(w http.ResponseWriter, r *http.Request) {
	usr := middleware.GetUserFromContext(r.Context())

	balance, err := h.walletService.GetBalance(r.Context(), usr.ID)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, balance)
}

// ListTransactions handles listing wallet transactions
func (h *WalletHandler) ListTransactions(w http.ResponseWriter, r *http.Request) {
	usr := middleware.GetUserFromContext(r.Context())

	pagination := common.DefaultPagination()
	if cursor := r.URL.Query().Get("cursor"); cursor != "" {
		pagination.Cursor = cursor
	}

	filter := domainwallet.TransactionFilter{
		UserID: &usr.ID,
	}

	// Type filter
	if txType := r.URL.Query().Get("type"); txType != "" {
		t := domainwallet.TransactionType(txType)
		filter.Type = &t
	}

	result, err := h.walletService.ListTransactions(r.Context(), filter, pagination)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, response.FromPaginatedResult(result))
}

// ApplyToOrderRequest represents request to apply wallet to order
type ApplyToOrderRequest struct {
	OrderID   uuid.UUID `json:"order_id"`
	AmountSDG float64   `json:"amount_sdg"`
}

// ApplyToOrder handles applying wallet balance to an order
func (h *WalletHandler) ApplyToOrder(w http.ResponseWriter, r *http.Request) {
	usr := middleware.GetUserFromContext(r.Context())

	var req ApplyToOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	// Convert SDG to piastres
	amountPiastres := int64(req.AmountSDG * 100)

	input := domainwallet.ApplyWalletInput{
		UserID:         usr.ID,
		OrderID:        req.OrderID,
		AmountPiastres: amountPiastres,
	}

	result, err := h.walletService.ApplyToOrder(r.Context(), input)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, result)
}

// RefundRequest represents refund request (admin only)
type RefundRequest struct {
	UserID    uuid.UUID `json:"user_id"`
	OrderID   uuid.UUID `json:"order_id"`
	AmountSDG float64   `json:"amount_sdg"`
	Reason    string    `json:"reason"`
}

// Refund handles refunding to wallet (admin only)
func (h *WalletHandler) Refund(w http.ResponseWriter, r *http.Request) {
	usr := middleware.GetUserFromContext(r.Context())

	var req RefundRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	amountPiastres := int64(req.AmountSDG * 100)

	input := domainwallet.RefundInput{
		UserID:         req.UserID,
		OrderID:        req.OrderID,
		AmountPiastres: amountPiastres,
		Reason:         req.Reason,
	}

	result, err := h.walletService.Refund(r.Context(), input, usr.ID)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, result)
}

// AdjustmentRequest represents wallet adjustment request (admin only)
type AdjustmentRequest struct {
	UserID      uuid.UUID `json:"user_id"`
	AmountSDG   float64   `json:"amount_sdg"` // Can be negative for debit
	Description string    `json:"description"`
}

// CreateAdjustment handles creating a wallet adjustment (admin only)
func (h *WalletHandler) CreateAdjustment(w http.ResponseWriter, r *http.Request) {
	usr := middleware.GetUserFromContext(r.Context())

	var req AdjustmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	amountPiastres := int64(req.AmountSDG * 100)

	result, err := h.walletService.CreateAdjustment(r.Context(), req.UserID, amountPiastres, req.Description, usr.ID)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, result)
}
