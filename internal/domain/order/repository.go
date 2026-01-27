package order

import (
	"context"

	"github.com/google/uuid"
	"github.com/sawaa/backend/internal/domain/common"
)

// Repository defines the order data access interface
type Repository interface {
	// Order CRUD
	Create(ctx context.Context, order *Order) error
	GetByID(ctx context.Context, id uuid.UUID) (*Order, error)
	GetByIDWithDetails(ctx context.Context, id uuid.UUID) (*Order, error) // Includes travelers, documents
	Update(ctx context.Context, order *Order) error
	List(ctx context.Context, filter OrderFilter, pagination common.Pagination) (*common.PaginatedResult[Order], error)

	// Traveler operations
	CreateTraveler(ctx context.Context, traveler *Traveler) error
	GetTravelersByOrderID(ctx context.Context, orderID uuid.UUID) ([]Traveler, error)

	// Document operations
	CreateDocument(ctx context.Context, doc *Document) error
	GetDocumentsByOrderID(ctx context.Context, orderID uuid.UUID) ([]Document, error)
	CountDocumentsByCategory(ctx context.Context, orderID uuid.UUID, category DocumentCategory) (int, error)

	// Expiration queries
	GetExpiredOrders(ctx context.Context) ([]Order, error)
}
