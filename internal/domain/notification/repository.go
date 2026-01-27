package notification

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Repository defines the notification repository interface
type Repository interface {
	// Create a notification in the outbox
	Create(ctx context.Context, notification *Outbox) error

	// Get a notification by ID
	GetByID(ctx context.Context, id uuid.UUID) (*Outbox, error)

	// Update a notification
	Update(ctx context.Context, notification *Outbox) error

	// Get pending notifications for processing
	GetPending(ctx context.Context, limit int) ([]Outbox, error)

	// Delete old sent notifications
	DeleteOlderThan(ctx context.Context, before time.Time) (int64, error)
}
