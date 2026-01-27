package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/sawaa/backend/internal/domain/common"
	"github.com/sawaa/backend/internal/domain/notification"
)

// NotificationRepository implements notification.Repository for PostgreSQL
type NotificationRepository struct {
	db *sql.DB
}

// NewNotificationRepository creates a new notification repository
func NewNotificationRepository(db *sql.DB) *NotificationRepository {
	return &NotificationRepository{db: db}
}

// Create creates a new notification in the outbox
func (r *NotificationRepository) Create(ctx context.Context, n *notification.Outbox) error {
	query := `
		INSERT INTO notification_outbox (
			id, user_id, email, type, subject, body, status, retries, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.db.ExecContext(ctx, query,
		n.ID, n.UserID, n.Email, n.Type, n.Subject, n.Body, n.Status, n.Retries, n.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create notification: %w", err)
	}
	return nil
}

// GetByID gets a notification by ID
func (r *NotificationRepository) GetByID(ctx context.Context, id uuid.UUID) (*notification.Outbox, error) {
	query := `
		SELECT id, user_id, email, type, subject, body, status, retries, sent_at, failed_at, created_at
		FROM notification_outbox WHERE id = $1
	`
	n := &notification.Outbox{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&n.ID, &n.UserID, &n.Email, &n.Type, &n.Subject, &n.Body,
		&n.Status, &n.Retries, &n.SentAt, &n.FailedAt, &n.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, common.NewNotFoundError("Notification")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get notification: %w", err)
	}
	return n, nil
}

// Update updates a notification
func (r *NotificationRepository) Update(ctx context.Context, n *notification.Outbox) error {
	query := `
		UPDATE notification_outbox SET 
			status = $2, retries = $3, sent_at = $4, failed_at = $5
		WHERE id = $1
	`
	result, err := r.db.ExecContext(ctx, query,
		n.ID, n.Status, n.Retries, n.SentAt, n.FailedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to update notification: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return common.NewNotFoundError("Notification")
	}
	return nil
}

// GetPending gets pending notifications for processing
func (r *NotificationRepository) GetPending(ctx context.Context, limit int) ([]notification.Outbox, error) {
	query := `
		SELECT id, user_id, email, type, subject, body, status, retries, sent_at, failed_at, created_at
		FROM notification_outbox 
		WHERE status = $1 
		ORDER BY created_at 
		LIMIT $2
	`
	rows, err := r.db.QueryContext(ctx, query, notification.StatusPending, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending notifications: %w", err)
	}
	defer rows.Close()

	var notifications []notification.Outbox
	for rows.Next() {
		var n notification.Outbox
		if err := rows.Scan(
			&n.ID, &n.UserID, &n.Email, &n.Type, &n.Subject, &n.Body,
			&n.Status, &n.Retries, &n.SentAt, &n.FailedAt, &n.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan notification: %w", err)
		}
		notifications = append(notifications, n)
	}
	return notifications, nil
}

// DeleteOlderThan deletes sent notifications older than the specified time
func (r *NotificationRepository) DeleteOlderThan(ctx context.Context, before time.Time) (int64, error) {
	query := `DELETE FROM notification_outbox WHERE status = $1 AND sent_at < $2`
	result, err := r.db.ExecContext(ctx, query, notification.StatusSent, before)
	if err != nil {
		return 0, fmt.Errorf("failed to delete old notifications: %w", err)
	}
	return result.RowsAffected()
}
