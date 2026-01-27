package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"

	"github.com/sawaa/backend/internal/domain/chat"
	"github.com/sawaa/backend/internal/domain/common"
)

// ChatRepository implements chat.Repository for PostgreSQL
type ChatRepository struct {
	db *sql.DB
}

// NewChatRepository creates a new chat repository
func NewChatRepository(db *sql.DB) *ChatRepository {
	return &ChatRepository{db: db}
}

// CreateThread creates a chat thread
func (r *ChatRepository) CreateThread(ctx context.Context, t *chat.Thread) error {
	query := `
		INSERT INTO chat_threads (
			id, user_id, order_id, subject, last_message_at,
			user_unread_count, admin_unread_count, is_closed, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err := r.db.ExecContext(ctx, query,
		t.ID, t.UserID, t.OrderID, t.Subject, t.LastMessageAt,
		t.UserUnreadCount, t.AdminUnreadCount, t.IsClosed, t.CreatedAt, t.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create thread: %w", err)
	}
	return nil
}

// GetThreadByID gets a thread by ID
func (r *ChatRepository) GetThreadByID(ctx context.Context, id uuid.UUID) (*chat.Thread, error) {
	query := `
		SELECT id, user_id, order_id, subject, last_message_at,
		       user_unread_count, admin_unread_count, user_last_read_at, admin_last_read_at,
		       is_closed, closed_at, created_at, updated_at
		FROM chat_threads WHERE id = $1
	`
	t := &chat.Thread{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&t.ID, &t.UserID, &t.OrderID, &t.Subject, &t.LastMessageAt,
		&t.UserUnreadCount, &t.AdminUnreadCount, &t.UserLastReadAt, &t.AdminLastReadAt,
		&t.IsClosed, &t.ClosedAt, &t.CreatedAt, &t.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, common.NewNotFoundError("Thread")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get thread: %w", err)
	}
	return t, nil
}

// UpdateThread updates a thread
func (r *ChatRepository) UpdateThread(ctx context.Context, t *chat.Thread) error {
	query := `
		UPDATE chat_threads SET 
			subject = $2, last_message_at = $3,
			user_unread_count = $4, admin_unread_count = $5,
			user_last_read_at = $6, admin_last_read_at = $7,
			is_closed = $8, closed_at = $9, updated_at = $10
		WHERE id = $1
	`
	result, err := r.db.ExecContext(ctx, query,
		t.ID, t.Subject, t.LastMessageAt,
		t.UserUnreadCount, t.AdminUnreadCount,
		t.UserLastReadAt, t.AdminLastReadAt,
		t.IsClosed, t.ClosedAt, t.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to update thread: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return common.NewNotFoundError("Thread")
	}
	return nil
}

// ListThreads lists threads with filtering and pagination
func (r *ChatRepository) ListThreads(ctx context.Context, filter chat.ThreadFilter, pagination common.Pagination) (*common.PaginatedResult[chat.Thread], error) {
	baseQuery := `
		SELECT id, user_id, order_id, subject, last_message_at,
		       user_unread_count, admin_unread_count, user_last_read_at, admin_last_read_at,
		       is_closed, closed_at, created_at, updated_at
		FROM chat_threads WHERE 1=1
	`

	var args []any
	argNum := 1
	whereClause := ""

	if filter.UserID != nil {
		whereClause += fmt.Sprintf(" AND user_id = $%d", argNum)
		args = append(args, *filter.UserID)
		argNum++
	}

	if filter.OrderID != nil {
		whereClause += fmt.Sprintf(" AND order_id = $%d", argNum)
		args = append(args, *filter.OrderID)
		argNum++
	}

	if filter.IsClosed != nil {
		whereClause += fmt.Sprintf(" AND is_closed = $%d", argNum)
		args = append(args, *filter.IsClosed)
		argNum++
	}

	if filter.HasUnreadAdmin != nil && *filter.HasUnreadAdmin {
		whereClause += " AND admin_unread_count > 0"
	}

	if pagination.Cursor != "" {
		cursor, _ := common.DecodeCursor(pagination.Cursor)
		if cursor != nil {
			whereClause += fmt.Sprintf(" AND last_message_at < $%d", argNum)
			args = append(args, cursor.CreatedAt)
			argNum++
		}
	}

	query := baseQuery + whereClause + " ORDER BY last_message_at DESC, id DESC LIMIT $" + fmt.Sprint(argNum)
	args = append(args, pagination.Limit+1)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list threads: %w", err)
	}
	defer rows.Close()

	var threads []chat.Thread
	for rows.Next() {
		var t chat.Thread
		if err := rows.Scan(
			&t.ID, &t.UserID, &t.OrderID, &t.Subject, &t.LastMessageAt,
			&t.UserUnreadCount, &t.AdminUnreadCount, &t.UserLastReadAt, &t.AdminLastReadAt,
			&t.IsClosed, &t.ClosedAt, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan thread: %w", err)
		}
		threads = append(threads, t)
	}

	hasMore := len(threads) > pagination.Limit
	if hasMore {
		threads = threads[:pagination.Limit]
	}

	var nextCursor *string
	if hasMore && len(threads) > 0 {
		last := threads[len(threads)-1]
		cursor := common.EncodeCursor(last.ID.String(), last.LastMessageAt)
		nextCursor = &cursor
	}

	return &common.PaginatedResult[chat.Thread]{
		Items:      threads,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

// CreateMessage creates a chat message
func (r *ChatRepository) CreateMessage(ctx context.Context, m *chat.Message) error {
	query := `
		INSERT INTO chat_messages (id, thread_id, sender_id, content, is_admin, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.db.ExecContext(ctx, query,
		m.ID, m.ThreadID, m.SenderID, m.Content, m.IsAdmin, m.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create message: %w", err)
	}
	return nil
}

// ListMessages lists messages in a thread
func (r *ChatRepository) ListMessages(ctx context.Context, filter chat.MessageFilter, pagination common.Pagination) (*common.PaginatedResult[chat.Message], error) {
	baseQuery := `
		SELECT id, thread_id, sender_id, content, is_admin, created_at
		FROM chat_messages WHERE 1=1
	`

	var args []any
	argNum := 1
	whereClause := ""

	if filter.ThreadID != nil {
		whereClause += fmt.Sprintf(" AND thread_id = $%d", argNum)
		args = append(args, *filter.ThreadID)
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
		return nil, fmt.Errorf("failed to list messages: %w", err)
	}
	defer rows.Close()

	var messages []chat.Message
	for rows.Next() {
		var m chat.Message
		if err := rows.Scan(
			&m.ID, &m.ThreadID, &m.SenderID, &m.Content, &m.IsAdmin, &m.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan message: %w", err)
		}
		messages = append(messages, m)
	}

	hasMore := len(messages) > pagination.Limit
	if hasMore {
		messages = messages[:pagination.Limit]
	}

	var nextCursor *string
	if hasMore && len(messages) > 0 {
		last := messages[len(messages)-1]
		cursor := common.EncodeCursor(last.ID.String(), last.CreatedAt)
		nextCursor = &cursor
	}

	return &common.PaginatedResult[chat.Message]{
		Items:      messages,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

// WithTx executes a function within a transaction
func (r *ChatRepository) WithTx(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	ctxWithTx := context.WithValue(ctx, txKey{}, tx)

	if err := fn(ctxWithTx); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return fmt.Errorf("rollback failed: %v (original error: %w)", rbErr, err)
		}
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}
