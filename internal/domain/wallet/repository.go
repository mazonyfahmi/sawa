package wallet

import (
	"context"

	"github.com/google/uuid"

	"github.com/sawaa/backend/internal/domain/common"
)

// Repository defines the wallet repository interface
type Repository interface {
	// Balance operations
	GetBalance(ctx context.Context, userID uuid.UUID) (*Balance, error)

	// Transaction operations
	Create(ctx context.Context, tx *Transaction) error
	List(ctx context.Context, filter TransactionFilter, pagination common.Pagination) (*common.PaginatedResult[Transaction], error)

	// Atomic operations
	CreditFromReceipt(ctx context.Context, userID, receiptID uuid.UUID, amount int64, description string) error
	DebitForOrder(ctx context.Context, userID, orderID uuid.UUID, amount int64, description string) error
}
