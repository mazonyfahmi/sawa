package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/sawaa/backend/internal/domain/audit"
	"github.com/sawaa/backend/internal/domain/common"
)

// AuditRepository implements audit.Repository for PostgreSQL
type AuditRepository struct {
	db *sql.DB
}

// NewAuditRepository creates a new audit repository
func NewAuditRepository(db *sql.DB) *AuditRepository {
	return &AuditRepository{db: db}
}

// Create creates an audit log entry
func (r *AuditRepository) Create(ctx context.Context, log *audit.Log) error {
	oldJSON, _ := json.Marshal(log.OldValues)
	newJSON, _ := json.Marshal(log.NewValues)

	query := `
		INSERT INTO audit_logs (
			id, user_id, action, entity_type, entity_id, old_values, new_values,
			ip_address, user_agent, request_id, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := r.db.ExecContext(ctx, query,
		log.ID, log.UserID, log.Action, log.EntityType, log.EntityID,
		oldJSON, newJSON, log.IPAddress, log.UserAgent, log.RequestID, log.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create audit log: %w", err)
	}
	return nil
}

// GetByID gets an audit log by ID
func (r *AuditRepository) GetByID(ctx context.Context, id uuid.UUID) (*audit.Log, error) {
	query := `
		SELECT id, user_id, action, entity_type, entity_id, old_values, new_values,
		       ip_address, user_agent, request_id, created_at
		FROM audit_logs WHERE id = $1
	`
	log := &audit.Log{}
	var oldJSON, newJSON []byte
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&log.ID, &log.UserID, &log.Action, &log.EntityType, &log.EntityID,
		&oldJSON, &newJSON, &log.IPAddress, &log.UserAgent, &log.RequestID, &log.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, common.NewNotFoundError("Audit log")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get audit log: %w", err)
	}

	if oldJSON != nil {
		_ = json.Unmarshal(oldJSON, &log.OldValues) // Ignore error - optional field
	}
	if newJSON != nil {
		_ = json.Unmarshal(newJSON, &log.NewValues) // Ignore error - optional field
	}

	return log, nil
}

// List lists audit logs with filtering and pagination
func (r *AuditRepository) List(ctx context.Context, filter audit.LogFilter, pagination common.Pagination) (*common.PaginatedResult[audit.Log], error) {
	baseQuery := `
		SELECT id, user_id, action, entity_type, entity_id, old_values, new_values,
		       ip_address, user_agent, request_id, created_at
		FROM audit_logs WHERE 1=1
	`

	var args []any
	argNum := 1
	whereClause := ""

	if filter.UserID != nil {
		whereClause += fmt.Sprintf(" AND user_id = $%d", argNum)
		args = append(args, *filter.UserID)
		argNum++
	}

	if filter.Action != nil {
		whereClause += fmt.Sprintf(" AND action = $%d", argNum)
		args = append(args, *filter.Action)
		argNum++
	}

	if filter.EntityType != nil {
		whereClause += fmt.Sprintf(" AND entity_type = $%d", argNum)
		args = append(args, *filter.EntityType)
		argNum++
	}

	if filter.EntityID != nil {
		whereClause += fmt.Sprintf(" AND entity_id = $%d", argNum)
		args = append(args, *filter.EntityID)
		argNum++
	}

	if filter.From != nil {
		whereClause += fmt.Sprintf(" AND created_at >= $%d", argNum)
		args = append(args, *filter.From)
		argNum++
	}

	if filter.To != nil {
		whereClause += fmt.Sprintf(" AND created_at <= $%d", argNum)
		args = append(args, *filter.To)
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
		return nil, fmt.Errorf("failed to list audit logs: %w", err)
	}
	defer rows.Close()

	var logs []audit.Log
	for rows.Next() {
		var l audit.Log
		var oldJSON, newJSON []byte
		if err := rows.Scan(
			&l.ID, &l.UserID, &l.Action, &l.EntityType, &l.EntityID,
			&oldJSON, &newJSON, &l.IPAddress, &l.UserAgent, &l.RequestID, &l.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan audit log: %w", err)
		}
		if oldJSON != nil {
			_ = json.Unmarshal(oldJSON, &l.OldValues) // Ignore error - optional field
		}
		if newJSON != nil {
			_ = json.Unmarshal(newJSON, &l.NewValues) // Ignore error - optional field
		}
		logs = append(logs, l)
	}

	hasMore := len(logs) > pagination.Limit
	if hasMore {
		logs = logs[:pagination.Limit]
	}

	var nextCursor *string
	if hasMore && len(logs) > 0 {
		last := logs[len(logs)-1]
		cursor := common.EncodeCursor(last.ID.String(), last.CreatedAt)
		nextCursor = &cursor
	}

	return &common.PaginatedResult[audit.Log]{
		Items:      logs,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

// DeleteOlderThan deletes audit logs older than the specified time
func (r *AuditRepository) DeleteOlderThan(ctx context.Context, before time.Time) (int64, error) {
	query := `DELETE FROM audit_logs WHERE created_at < $1`
	result, err := r.db.ExecContext(ctx, query, before)
	if err != nil {
		return 0, fmt.Errorf("failed to delete old audit logs: %w", err)
	}
	return result.RowsAffected()
}
