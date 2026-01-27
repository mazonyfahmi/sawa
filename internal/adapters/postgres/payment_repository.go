package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"

	"github.com/sawaa/backend/internal/domain/common"
	"github.com/sawaa/backend/internal/domain/payment"
)

// PaymentRepository implements payment.Repository for PostgreSQL
type PaymentRepository struct {
	db *sql.DB
}

// NewPaymentRepository creates a new payment repository
func NewPaymentRepository(db *sql.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

// Create creates a new payment receipt
func (r *PaymentRepository) Create(ctx context.Context, receipt *payment.Receipt) error {
	query := `
		INSERT INTO payment_receipts (
			id, order_id, idempotency_key, amount_piastres, file_key, file_name,
			file_size, content_type, status, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err := r.db.ExecContext(ctx, query,
		receipt.ID, receipt.OrderID, receipt.IdempotencyKey, receipt.AmountPiastres,
		receipt.FileKey, receipt.FileName, receipt.FileSize, receipt.ContentType,
		receipt.Status, receipt.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create receipt: %w", err)
	}
	return nil
}

// GetByID gets a receipt by ID
func (r *PaymentRepository) GetByID(ctx context.Context, id uuid.UUID) (*payment.Receipt, error) {
	query := `
		SELECT id, order_id, idempotency_key, amount_piastres, file_key, file_name,
		       file_size, content_type, status, reviewed_by, reviewed_at, rejection_reason,
		       created_at
		FROM payment_receipts WHERE id = $1
	`
	receipt := &payment.Receipt{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&receipt.ID, &receipt.OrderID, &receipt.IdempotencyKey, &receipt.AmountPiastres,
		&receipt.FileKey, &receipt.FileName, &receipt.FileSize, &receipt.ContentType,
		&receipt.Status, &receipt.ReviewedBy, &receipt.ReviewedAt, &receipt.RejectionReason,
		&receipt.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, common.NewNotFoundError("Receipt")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get receipt: %w", err)
	}
	return receipt, nil
}

// GetByIdempotencyKey gets a receipt by idempotency key
func (r *PaymentRepository) GetByIdempotencyKey(ctx context.Context, key string) (*payment.Receipt, error) {
	query := `
		SELECT id, order_id, idempotency_key, amount_piastres, file_key, file_name,
		       file_size, content_type, status, reviewed_by, reviewed_at, rejection_reason,
		       created_at
		FROM payment_receipts WHERE idempotency_key = $1
	`
	receipt := &payment.Receipt{}
	err := r.db.QueryRowContext(ctx, query, key).Scan(
		&receipt.ID, &receipt.OrderID, &receipt.IdempotencyKey, &receipt.AmountPiastres,
		&receipt.FileKey, &receipt.FileName, &receipt.FileSize, &receipt.ContentType,
		&receipt.Status, &receipt.ReviewedBy, &receipt.ReviewedAt, &receipt.RejectionReason,
		&receipt.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, common.NewNotFoundError("Receipt")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get receipt: %w", err)
	}
	return receipt, nil
}

// Update updates a receipt
func (r *PaymentRepository) Update(ctx context.Context, receipt *payment.Receipt) error {
	query := `
		UPDATE payment_receipts SET 
			status = $2, reviewed_by = $3, reviewed_at = $4, rejection_reason = $5
		WHERE id = $1
	`
	result, err := r.db.ExecContext(ctx, query,
		receipt.ID, receipt.Status, receipt.ReviewedBy, receipt.ReviewedAt, receipt.RejectionReason,
	)
	if err != nil {
		return fmt.Errorf("failed to update receipt: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return common.NewNotFoundError("Receipt")
	}
	return nil
}

// List lists receipts with filtering and pagination
func (r *PaymentRepository) List(ctx context.Context, filter payment.ReceiptFilter, pagination common.Pagination) (*common.PaginatedResult[payment.Receipt], error) {
	baseQuery := `
		SELECT id, order_id, idempotency_key, amount_piastres, file_key, file_name,
		       file_size, content_type, status, reviewed_by, reviewed_at, rejection_reason,
		       created_at
		FROM payment_receipts WHERE 1=1
	`

	var args []any
	argNum := 1
	whereClause := ""

	if filter.OrderID != nil {
		whereClause += fmt.Sprintf(" AND order_id = $%d", argNum)
		args = append(args, *filter.OrderID)
		argNum++
	}

	if filter.Status != nil {
		whereClause += fmt.Sprintf(" AND status = $%d", argNum)
		args = append(args, *filter.Status)
		argNum++
	}

	if pagination.Cursor != "" {
		cursor, _ := common.DecodeCursor(pagination.Cursor)
		if cursor != nil {
			whereClause += fmt.Sprintf(" AND created_at < $%d", argNum)
			args = append(args, cursor.CreatedAt)
			argNum++
		}
	}

	query := baseQuery + whereClause + " ORDER BY created_at DESC, id DESC LIMIT $" + fmt.Sprint(argNum)
	args = append(args, pagination.Limit+1)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list receipts: %w", err)
	}
	defer rows.Close()

	var receipts []payment.Receipt
	for rows.Next() {
		var receipt payment.Receipt
		if err := rows.Scan(
			&receipt.ID, &receipt.OrderID, &receipt.IdempotencyKey, &receipt.AmountPiastres,
			&receipt.FileKey, &receipt.FileName, &receipt.FileSize, &receipt.ContentType,
			&receipt.Status, &receipt.ReviewedBy, &receipt.ReviewedAt, &receipt.RejectionReason,
			&receipt.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan receipt: %w", err)
		}
		receipts = append(receipts, receipt)
	}

	hasMore := len(receipts) > pagination.Limit
	if hasMore {
		receipts = receipts[:pagination.Limit]
	}

	var nextCursor *string
	if hasMore && len(receipts) > 0 {
		last := receipts[len(receipts)-1]
		cursor := common.EncodeCursor(last.ID.String(), last.CreatedAt)
		nextCursor = &cursor
	}

	return &common.PaginatedResult[payment.Receipt]{
		Items:      receipts,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

// CountByOrderID counts receipts by order ID
func (r *PaymentRepository) CountByOrderID(ctx context.Context, orderID uuid.UUID) (int, error) {
	query := `SELECT COUNT(*) FROM payment_receipts WHERE order_id = $1`
	var count int
	err := r.db.QueryRowContext(ctx, query, orderID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count receipts: %w", err)
	}
	return count, nil
}

// VoidPendingReceipts voids all pending receipts for an order except the specified one
func (r *PaymentRepository) VoidPendingReceipts(ctx context.Context, orderID uuid.UUID, exceptID uuid.UUID) error {
	query := `
		UPDATE payment_receipts SET status = $1
		WHERE order_id = $2 AND id != $3 AND status = $4
	`
	_, err := r.db.ExecContext(ctx, query, payment.ReceiptStatusVoid, orderID, exceptID, payment.ReceiptStatusPending)
	if err != nil {
		return fmt.Errorf("failed to void receipts: %w", err)
	}
	return nil
}
