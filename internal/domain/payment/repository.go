package payment

import (
	"context"

	"github.com/google/uuid"
	"github.com/sawaa/backend/internal/domain/common"
)

// Repository defines the payment data access interface
type Repository interface {
	// Receipt CRUD
	Create(ctx context.Context, receipt *Receipt) error
	GetByID(ctx context.Context, id uuid.UUID) (*Receipt, error)
	GetByIdempotencyKey(ctx context.Context, key string) (*Receipt, error)
	Update(ctx context.Context, receipt *Receipt) error
	List(ctx context.Context, filter ReceiptFilter, pagination common.Pagination) (*common.PaginatedResult[Receipt], error)

	// Receipt queries
	CountByOrderID(ctx context.Context, orderID uuid.UUID) (int, error)
	VoidPendingReceipts(ctx context.Context, orderID uuid.UUID, exceptID uuid.UUID) error
}
