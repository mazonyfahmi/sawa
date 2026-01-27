package chat

import (
	"context"

	"github.com/google/uuid"

	"github.com/sawaa/backend/internal/domain/common"
)

// Repository defines the chat repository interface
type Repository interface {
	// Thread operations
	CreateThread(ctx context.Context, thread *Thread) error
	GetThreadByID(ctx context.Context, id uuid.UUID) (*Thread, error)
	UpdateThread(ctx context.Context, thread *Thread) error
	ListThreads(ctx context.Context, filter ThreadFilter, pagination common.Pagination) (*common.PaginatedResult[Thread], error)

	// Message operations
	CreateMessage(ctx context.Context, msg *Message) error
	ListMessages(ctx context.Context, filter MessageFilter, pagination common.Pagination) (*common.PaginatedResult[Message], error)
}
