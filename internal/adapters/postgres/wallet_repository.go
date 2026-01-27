package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/sawaa/backend/internal/domain/common"
	"github.com/sawaa/backend/internal/domain/wallet"
)

// WalletRepository implements wallet.Repository for PostgreSQL
type WalletRepository struct {
	db *sql.DB
}

// NewWalletRepository creates a new wallet repository
func NewWalletRepository(db *sql.DB) *WalletRepository {
	return &WalletRepository{db: db}
}

// GetBalance gets user's wallet balance
func (r *WalletRepository) GetBalance(ctx context.Context, userID uuid.UUID) (*wallet.Balance, error) {
	query := `SELECT user_id, balance_piastres FROM wallet_balances WHERE user_id = $1`
	balance := &wallet.Balance{UserID: userID, BalancePiastres: 0}
	err := r.db.QueryRowContext(ctx, query, userID).Scan(&balance.UserID, &balance.BalancePiastres)
	if err == sql.ErrNoRows {
		// User has no transactions, balance is 0
		return balance, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get balance: %w", err)
	}
	return balance, nil
}

// Create creates a wallet transaction
func (r *WalletRepository) Create(ctx context.Context, tx *wallet.Transaction) error {
	query := `
		INSERT INTO wallet_transactions (
			id, user_id, order_id, receipt_id, type, amount_piastres, description, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.db.ExecContext(ctx, query,
		tx.ID, tx.UserID, tx.OrderID, tx.ReceiptID, tx.Type,
		tx.AmountPiastres, tx.Description, tx.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}
	return nil
}

// List lists wallet transactions
func (r *WalletRepository) List(ctx context.Context, filter wallet.TransactionFilter, pagination common.Pagination) (*common.PaginatedResult[wallet.Transaction], error) {
	baseQuery := `
		SELECT id, user_id, order_id, receipt_id, type, amount_piastres, description, created_at
		FROM wallet_transactions WHERE 1=1
	`

	var args []any
	argNum := 1
	whereClause := ""

	if filter.UserID != nil {
		whereClause += fmt.Sprintf(" AND user_id = $%d", argNum)
		args = append(args, *filter.UserID)
		argNum++
	}

	if filter.Type != nil {
		whereClause += fmt.Sprintf(" AND type = $%d", argNum)
		args = append(args, *filter.Type)
		argNum++
	}

	if filter.OrderID != nil {
		whereClause += fmt.Sprintf(" AND order_id = $%d", argNum)
		args = append(args, *filter.OrderID)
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
		return nil, fmt.Errorf("failed to list transactions: %w", err)
	}
	defer rows.Close()

	var transactions []wallet.Transaction
	for rows.Next() {
		var tx wallet.Transaction
		if err := rows.Scan(
			&tx.ID, &tx.UserID, &tx.OrderID, &tx.ReceiptID, &tx.Type,
			&tx.AmountPiastres, &tx.Description, &tx.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan transaction: %w", err)
		}
		transactions = append(transactions, tx)
	}

	hasMore := len(transactions) > pagination.Limit
	if hasMore {
		transactions = transactions[:pagination.Limit]
	}

	var nextCursor *string
	if hasMore && len(transactions) > 0 {
		last := transactions[len(transactions)-1]
		cursor := common.EncodeCursor(last.ID.String(), last.CreatedAt)
		nextCursor = &cursor
	}

	return &common.PaginatedResult[wallet.Transaction]{
		Items:      transactions,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

// CreditFromReceipt credits wallet from an approved receipt
func (r *WalletRepository) CreditFromReceipt(ctx context.Context, userID, receiptID uuid.UUID, amount int64, description string) error {
	tx := &wallet.Transaction{
		ID:             uuid.New(),
		UserID:         userID,
		ReceiptID:      &receiptID,
		Type:           wallet.TransactionTypeCredit,
		AmountPiastres: amount,
		Description:    description,
		CreatedAt:      time.Now(),
	}
	return r.Create(ctx, tx)
}

// DebitForOrder debits wallet for an order payment
func (r *WalletRepository) DebitForOrder(ctx context.Context, userID, orderID uuid.UUID, amount int64, description string) error {
	tx := &wallet.Transaction{
		ID:             uuid.New(),
		UserID:         userID,
		OrderID:        &orderID,
		Type:           wallet.TransactionTypeDebit,
		AmountPiastres: amount,
		Description:    description,
		CreatedAt:      time.Now(),
	}
	return r.Create(ctx, tx)
}
