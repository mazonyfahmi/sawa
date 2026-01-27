package wallet

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"github.com/sawaa/backend/internal/domain/audit"
	"github.com/sawaa/backend/internal/domain/common"
	"github.com/sawaa/backend/internal/domain/order"
	domainwallet "github.com/sawaa/backend/internal/domain/wallet"
)

// Service handles wallet business logic
type Service struct {
	walletRepo domainwallet.Repository
	orderRepo  order.Repository
	auditRepo  audit.Repository
}

// NewService creates a new wallet service
func NewService(
	walletRepo domainwallet.Repository,
	orderRepo order.Repository,
	auditRepo audit.Repository,
) *Service {
	return &Service{
		walletRepo: walletRepo,
		orderRepo:  orderRepo,
		auditRepo:  auditRepo,
	}
}

// GetBalance gets user's wallet balance
func (s *Service) GetBalance(ctx context.Context, userID uuid.UUID) (*domainwallet.Balance, error) {
	return s.walletRepo.GetBalance(ctx, userID)
}

// ListTransactions lists wallet transactions
func (s *Service) ListTransactions(ctx context.Context, filter domainwallet.TransactionFilter, pagination common.Pagination) (*common.PaginatedResult[domainwallet.Transaction], error) {
	return s.walletRepo.List(ctx, filter, pagination)
}

// ApplyResult contains result of applying wallet to order
type ApplyResult struct {
	Transaction    *domainwallet.Transaction `json:"transaction"`
	NewBalance     *domainwallet.Balance     `json:"new_balance"`
	OrderRemaining int64                     `json:"order_remaining_piastres"`
}

// ApplyToOrder applies wallet balance to an order
func (s *Service) ApplyToOrder(ctx context.Context, input domainwallet.ApplyWalletInput) (*ApplyResult, error) {
	// Get order
	ord, err := s.orderRepo.GetByID(ctx, input.OrderID)
	if err != nil {
		return nil, common.NewNotFoundError("Order")
	}

	// Check ownership
	if ord.UserID != input.UserID {
		return nil, common.NewForbiddenError("Access denied")
	}

	// Check order status
	if !ord.Status.CanUploadReceipt() {
		return nil, common.NewBadRequestError("Cannot apply wallet in current order status")
	}

	// Get balance
	balance, err := s.walletRepo.GetBalance(ctx, input.UserID)
	if err != nil {
		return nil, common.NewInternalError(err)
	}

	// Check sufficient balance
	if balance.BalancePiastres < input.AmountPiastres {
		return nil, common.NewPaymentRequiredError("Insufficient wallet balance")
	}

	// Calculate remaining order amount
	remaining := ord.TotalAmountPiastres - ord.WalletAmountPiastres - ord.BankAmountPiastres
	if input.AmountPiastres > remaining {
		input.AmountPiastres = remaining // Cap at remaining amount
	}

	// Create debit transaction
	tx := &domainwallet.Transaction{
		ID:             uuid.New(),
		UserID:         input.UserID,
		OrderID:        &input.OrderID,
		Type:           domainwallet.TransactionTypeDebit,
		AmountPiastres: input.AmountPiastres,
		Description:    "Payment applied to order",
		CreatedAt:      time.Now(),
	}

	// Create wallet transaction
	if err := s.walletRepo.Create(ctx, tx); err != nil {
		return nil, common.NewInternalError(err)
	}

	// Update order
	ord.WalletAmountPiastres += input.AmountPiastres
	ord.UpdatedAt = time.Now()

	// Check if fully paid
	if ord.WalletAmountPiastres+ord.BankAmountPiastres >= ord.TotalAmountPiastres {
		// Transition to PAYMENT_CONFIRMED
		stateMachine := order.NewStateMachine()
		if err := stateMachine.TransitionToPaymentConfirmed(ord); err == nil {
			log.Info().Str("order_id", ord.ID.String()).Msg("Order fully paid via wallet")
		}
	}

	if err := s.orderRepo.Update(ctx, ord); err != nil {
		return nil, common.NewInternalError(err)
	}

	// Get updated balance
	newBalance, _ := s.walletRepo.GetBalance(ctx, input.UserID)

	// Audit log
	s.logAudit(ctx, &input.UserID, audit.ActionCreate, audit.EntityWalletTransaction, &tx.ID, nil, tx)

	return &ApplyResult{
		Transaction:    tx,
		NewBalance:     newBalance,
		OrderRemaining: ord.TotalAmountPiastres - ord.WalletAmountPiastres - ord.BankAmountPiastres,
	}, nil
}

// RefundResult contains result of refund
type RefundResult struct {
	Transaction *domainwallet.Transaction `json:"transaction"`
	NewBalance  *domainwallet.Balance     `json:"new_balance"`
}

// Refund creates a refund transaction (admin only)
func (s *Service) Refund(ctx context.Context, input domainwallet.RefundInput, adminID uuid.UUID) (*RefundResult, error) {
	// Verify order exists
	ord, err := s.orderRepo.GetByID(ctx, input.OrderID)
	if err != nil {
		return nil, common.NewNotFoundError("Order")
	}

	// Create refund transaction
	tx := &domainwallet.Transaction{
		ID:             uuid.New(),
		UserID:         input.UserID,
		OrderID:        &input.OrderID,
		Type:           domainwallet.TransactionTypeRefund,
		AmountPiastres: input.AmountPiastres,
		Description:    input.Reason,
		CreatedAt:      time.Now(),
	}

	if err := s.walletRepo.Create(ctx, tx); err != nil {
		return nil, common.NewInternalError(err)
	}

	// Get updated balance
	newBalance, _ := s.walletRepo.GetBalance(ctx, input.UserID)

	// Audit log
	s.logAudit(ctx, &adminID, audit.ActionRefund, audit.EntityWalletTransaction, &tx.ID, nil, map[string]any{
		"order_id": ord.ID,
		"amount":   input.AmountPiastres,
		"reason":   input.Reason,
	})

	return &RefundResult{
		Transaction: tx,
		NewBalance:  newBalance,
	}, nil
}

// CreateAdjustment creates a manual adjustment (admin only)
func (s *Service) CreateAdjustment(ctx context.Context, userID uuid.UUID, amountPiastres int64, description string, adminID uuid.UUID) (*RefundResult, error) {
	txType := domainwallet.TransactionTypeAdjustment
	if amountPiastres < 0 {
		amountPiastres = -amountPiastres // Store as positive, type indicates direction
	}

	tx := &domainwallet.Transaction{
		ID:             uuid.New(),
		UserID:         userID,
		Type:           txType,
		AmountPiastres: amountPiastres,
		Description:    description,
		CreatedAt:      time.Now(),
	}

	if err := s.walletRepo.Create(ctx, tx); err != nil {
		return nil, common.NewInternalError(err)
	}

	// Get updated balance
	newBalance, _ := s.walletRepo.GetBalance(ctx, userID)

	// Audit log
	s.logAudit(ctx, &adminID, audit.ActionAdjustment, audit.EntityWalletTransaction, &tx.ID, nil, map[string]any{
		"user_id":     userID,
		"amount":      amountPiastres,
		"description": description,
	})

	return &RefundResult{
		Transaction: tx,
		NewBalance:  newBalance,
	}, nil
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
