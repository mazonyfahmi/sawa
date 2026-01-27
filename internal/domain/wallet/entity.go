package wallet

import (
	"time"

	"github.com/google/uuid"
)

// TransactionType represents the type of wallet transaction
type TransactionType string

const (
	TransactionTypeCredit     TransactionType = "CREDIT"
	TransactionTypeDebit      TransactionType = "DEBIT"
	TransactionTypeRefund     TransactionType = "REFUND"
	TransactionTypeAdjustment TransactionType = "ADJUSTMENT"
)

// Transaction represents a wallet ledger entry
type Transaction struct {
	ID             uuid.UUID       `json:"id"`
	UserID         uuid.UUID       `json:"user_id"`
	OrderID        *uuid.UUID      `json:"order_id,omitempty"`
	ReceiptID      *uuid.UUID      `json:"receipt_id,omitempty"`
	Type           TransactionType `json:"type"`
	AmountPiastres int64           `json:"amount_piastres"`
	Description    string          `json:"description,omitempty"`
	CreatedBy      *uuid.UUID      `json:"created_by,omitempty"` // Admin for adjustments
	CreatedAt      time.Time       `json:"created_at"`
}

// AmountSDG returns the amount in SDG for display
func (t *Transaction) AmountSDG() float64 {
	return float64(t.AmountPiastres) / 100.0
}

// IsCredit checks if transaction is a credit
func (t *Transaction) IsCredit() bool {
	return t.Type == TransactionTypeCredit || t.Type == TransactionTypeRefund
}

// Balance represents a user's wallet balance
type Balance struct {
	UserID          uuid.UUID `json:"user_id"`
	BalancePiastres int64     `json:"balance_piastres"`
}

// BalanceSDG returns the balance in SDG for display
func (b *Balance) BalanceSDG() float64 {
	return float64(b.BalancePiastres) / 100.0
}

// HasSufficientBalance checks if user has enough balance
func (b *Balance) HasSufficientBalance(amountPiastres int64) bool {
	return b.BalancePiastres >= amountPiastres
}

// CreditWalletInput represents input for crediting wallet
type CreditWalletInput struct {
	UserID         uuid.UUID `json:"user_id" validate:"required"`
	AmountPiastres int64     `json:"amount_piastres" validate:"required,gt=0"`
	ReceiptID      uuid.UUID `json:"receipt_id"`
	Description    string    `json:"description" validate:"required,max=500"`
}

// DebitWalletInput represents input for debiting wallet (order payment)
type DebitWalletInput struct {
	UserID         uuid.UUID `json:"user_id" validate:"required"`
	AmountPiastres int64     `json:"amount_piastres" validate:"required,gt=0"`
	OrderID        uuid.UUID `json:"order_id" validate:"required"`
	Description    string    `json:"description" validate:"required,max=500"`
}

// RefundInput represents input for refunding to wallet
type RefundInput struct {
	UserID         uuid.UUID `json:"user_id" validate:"required"`
	OrderID        uuid.UUID `json:"order_id" validate:"required"`
	AmountPiastres int64     `json:"amount_piastres" validate:"required,gt=0"`
	Reason         string    `json:"reason" validate:"required,max=500"`
}

// ApplyWalletInput represents input for applying wallet balance to order
type ApplyWalletInput struct {
	UserID         uuid.UUID `json:"user_id" validate:"required"`
	OrderID        uuid.UUID `json:"order_id" validate:"required"`
	AmountPiastres int64     `json:"amount_piastres" validate:"required,gt=0"`
}

// TransactionFilter for listing transactions
type TransactionFilter struct {
	UserID   *uuid.UUID
	Type     *TransactionType
	OrderID  *uuid.UUID
	DateFrom *time.Time
	DateTo   *time.Time
}
