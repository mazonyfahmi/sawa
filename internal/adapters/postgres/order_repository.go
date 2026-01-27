package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"

	"github.com/sawaa/backend/internal/domain/common"
	"github.com/sawaa/backend/internal/domain/order"
)

// OrderRepository implements order.Repository for PostgreSQL
type OrderRepository struct {
	db *sql.DB
}

// NewOrderRepository creates a new order repository
func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

// Create creates a new order
func (r *OrderRepository) Create(ctx context.Context, o *order.Order) error {
	query := `
		INSERT INTO orders (
			id, user_id, service_id, template_version_id, status, 
			total_amount_piastres, wallet_amount_piastres, bank_amount_piastres,
			notes, admin_notes, payment_deadline, submitted_at, completed_at,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`
	_, err := r.db.ExecContext(ctx, query,
		o.ID, o.UserID, o.ServiceID, o.TemplateVersionID, o.Status,
		o.TotalAmountPiastres, o.WalletAmountPiastres, o.BankAmountPiastres,
		o.Notes, o.AdminNotes, o.PaymentDeadline, o.SubmittedAt, o.CompletedAt,
		o.CreatedAt, o.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create order: %w", err)
	}
	return nil
}

// GetByID gets an order by ID
func (r *OrderRepository) GetByID(ctx context.Context, id uuid.UUID) (*order.Order, error) {
	query := `
		SELECT id, user_id, service_id, template_version_id, status,
		       total_amount_piastres, wallet_amount_piastres, bank_amount_piastres,
		       notes, admin_notes, payment_deadline, submitted_at, completed_at,
		       created_at, updated_at
		FROM orders WHERE id = $1 AND deleted_at IS NULL
	`
	o := &order.Order{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&o.ID, &o.UserID, &o.ServiceID, &o.TemplateVersionID, &o.Status,
		&o.TotalAmountPiastres, &o.WalletAmountPiastres, &o.BankAmountPiastres,
		&o.Notes, &o.AdminNotes, &o.PaymentDeadline, &o.SubmittedAt, &o.CompletedAt,
		&o.CreatedAt, &o.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, common.NewNotFoundError("Order")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get order: %w", err)
	}
	return o, nil
}

// GetByIDWithDetails gets an order with travelers and documents
func (r *OrderRepository) GetByIDWithDetails(ctx context.Context, id uuid.UUID) (*order.Order, error) {
	o, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Get travelers
	travelers, err := r.GetTravelersByOrderID(ctx, id)
	if err != nil {
		return nil, err
	}
	o.Travelers = travelers

	// Get documents
	documents, err := r.GetDocumentsByOrderID(ctx, id)
	if err != nil {
		return nil, err
	}
	o.Documents = documents

	return o, nil
}

// Update updates an order
func (r *OrderRepository) Update(ctx context.Context, o *order.Order) error {
	query := `
		UPDATE orders SET 
			status = $2, template_version_id = $3,
			total_amount_piastres = $4, wallet_amount_piastres = $5, bank_amount_piastres = $6,
			notes = $7, admin_notes = $8, payment_deadline = $9,
			submitted_at = $10, completed_at = $11, updated_at = $12
		WHERE id = $1 AND deleted_at IS NULL
	`
	result, err := r.db.ExecContext(ctx, query,
		o.ID, o.Status, o.TemplateVersionID,
		o.TotalAmountPiastres, o.WalletAmountPiastres, o.BankAmountPiastres,
		o.Notes, o.AdminNotes, o.PaymentDeadline,
		o.SubmittedAt, o.CompletedAt, o.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to update order: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return common.NewNotFoundError("Order")
	}
	return nil
}

// List lists orders with filtering and pagination
func (r *OrderRepository) List(ctx context.Context, filter order.OrderFilter, pagination common.Pagination) (*common.PaginatedResult[order.Order], error) {
	baseQuery := `
		SELECT id, user_id, service_id, template_version_id, status,
		       total_amount_piastres, wallet_amount_piastres, bank_amount_piastres,
		       notes, admin_notes, payment_deadline, submitted_at, completed_at,
		       created_at, updated_at
		FROM orders WHERE deleted_at IS NULL
	`

	var args []any
	argNum := 1
	whereClause := ""

	if filter.UserID != nil {
		whereClause += fmt.Sprintf(" AND user_id = $%d", argNum)
		args = append(args, *filter.UserID)
		argNum++
	}

	if filter.Status != nil {
		whereClause += fmt.Sprintf(" AND status = $%d", argNum)
		args = append(args, *filter.Status)
		argNum++
	}

	if filter.ServiceID != nil {
		whereClause += fmt.Sprintf(" AND service_id = $%d", argNum)
		args = append(args, *filter.ServiceID)
		argNum++
	}

	if pagination.Cursor != "" {
		cursor, _ := common.DecodeCursor(pagination.Cursor)
		if cursor != nil {
			whereClause += fmt.Sprintf(" AND id < $%d", argNum)
			args = append(args, cursor.ID)
			argNum++
		}
	}

	query := baseQuery + whereClause + " ORDER BY created_at DESC, id DESC LIMIT $" + fmt.Sprint(argNum)
	args = append(args, pagination.Limit+1)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list orders: %w", err)
	}
	defer rows.Close()

	var orders []order.Order
	for rows.Next() {
		var o order.Order
		if err := rows.Scan(
			&o.ID, &o.UserID, &o.ServiceID, &o.TemplateVersionID, &o.Status,
			&o.TotalAmountPiastres, &o.WalletAmountPiastres, &o.BankAmountPiastres,
			&o.Notes, &o.AdminNotes, &o.PaymentDeadline, &o.SubmittedAt, &o.CompletedAt,
			&o.CreatedAt, &o.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan order: %w", err)
		}
		orders = append(orders, o)
	}

	hasMore := len(orders) > pagination.Limit
	if hasMore {
		orders = orders[:pagination.Limit]
	}

	var nextCursor *string
	if hasMore && len(orders) > 0 {
		last := orders[len(orders)-1]
		cursor := common.EncodeCursor(last.ID.String(), last.CreatedAt)
		nextCursor = &cursor
	}

	return &common.PaginatedResult[order.Order]{
		Items:      orders,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

// CreateTraveler creates a traveler
func (r *OrderRepository) CreateTraveler(ctx context.Context, t *order.Traveler) error {
	query := `
		INSERT INTO order_travelers (
			id, order_id, full_name, nationality, passport_no, passport_expiry,
			date_of_birth, gender, notes, sort_order, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`
	_, err := r.db.ExecContext(ctx, query,
		t.ID, t.OrderID, t.FullName, t.Nationality, t.PassportNo, t.PassportExpiry,
		t.DateOfBirth, t.Gender, t.Notes, t.SortOrder, t.CreatedAt, t.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create traveler: %w", err)
	}
	return nil
}

// GetTravelersByOrderID gets travelers by order ID
func (r *OrderRepository) GetTravelersByOrderID(ctx context.Context, orderID uuid.UUID) ([]order.Traveler, error) {
	query := `
		SELECT id, order_id, full_name, nationality, passport_no, passport_expiry,
		       date_of_birth, gender, notes, sort_order, created_at, updated_at
		FROM order_travelers WHERE order_id = $1 ORDER BY sort_order
	`
	rows, err := r.db.QueryContext(ctx, query, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get travelers: %w", err)
	}
	defer rows.Close()

	var travelers []order.Traveler
	for rows.Next() {
		var t order.Traveler
		if err := rows.Scan(
			&t.ID, &t.OrderID, &t.FullName, &t.Nationality, &t.PassportNo, &t.PassportExpiry,
			&t.DateOfBirth, &t.Gender, &t.Notes, &t.SortOrder, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan traveler: %w", err)
		}
		travelers = append(travelers, t)
	}
	return travelers, nil
}

// CreateDocument creates a document
func (r *OrderRepository) CreateDocument(ctx context.Context, d *order.Document) error {
	query := `
		INSERT INTO order_documents (
			id, order_id, traveler_id, category, file_key, file_name,
			file_size, content_type, file_hash, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err := r.db.ExecContext(ctx, query,
		d.ID, d.OrderID, d.TravelerID, d.Category, d.FileKey, d.FileName,
		d.FileSize, d.ContentType, d.FileHash, d.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create document: %w", err)
	}
	return nil
}

// GetDocumentsByOrderID gets documents by order ID
func (r *OrderRepository) GetDocumentsByOrderID(ctx context.Context, orderID uuid.UUID) ([]order.Document, error) {
	query := `
		SELECT id, order_id, traveler_id, category, file_key, file_name,
		       file_size, content_type, file_hash, created_at
		FROM order_documents WHERE order_id = $1 ORDER BY created_at
	`
	rows, err := r.db.QueryContext(ctx, query, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get documents: %w", err)
	}
	defer rows.Close()

	var documents []order.Document
	for rows.Next() {
		var d order.Document
		if err := rows.Scan(
			&d.ID, &d.OrderID, &d.TravelerID, &d.Category, &d.FileKey, &d.FileName,
			&d.FileSize, &d.ContentType, &d.FileHash, &d.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan document: %w", err)
		}
		documents = append(documents, d)
	}
	return documents, nil
}

// CountDocumentsByCategory counts documents by category
func (r *OrderRepository) CountDocumentsByCategory(ctx context.Context, orderID uuid.UUID, category order.DocumentCategory) (int, error) {
	query := `SELECT COUNT(*) FROM order_documents WHERE order_id = $1 AND category = $2`
	var count int
	err := r.db.QueryRowContext(ctx, query, orderID, category).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count documents: %w", err)
	}
	return count, nil
}

// GetExpiredOrders gets orders past payment deadline
func (r *OrderRepository) GetExpiredOrders(ctx context.Context) ([]order.Order, error) {
	query := `
		SELECT id, user_id, service_id, status, total_amount_piastres,
		       wallet_amount_piastres, bank_amount_piastres, payment_deadline,
		       created_at, updated_at
		FROM orders 
		WHERE status = 'PAYMENT_REQUIRED' 
		  AND payment_deadline < NOW()
		  AND deleted_at IS NULL
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get expired orders: %w", err)
	}
	defer rows.Close()

	var orders []order.Order
	for rows.Next() {
		var o order.Order
		if err := rows.Scan(
			&o.ID, &o.UserID, &o.ServiceID, &o.Status, &o.TotalAmountPiastres,
			&o.WalletAmountPiastres, &o.BankAmountPiastres, &o.PaymentDeadline,
			&o.CreatedAt, &o.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan order: %w", err)
		}
		orders = append(orders, o)
	}
	return orders, nil
}

type txKey struct{}
