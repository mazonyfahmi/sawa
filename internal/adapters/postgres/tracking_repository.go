package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/sawaa/backend/internal/domain/common"
	"github.com/sawaa/backend/internal/domain/tracking"
)

// TrackingRepository implements tracking.Repository for PostgreSQL
type TrackingRepository struct {
	db *sql.DB
}

// NewTrackingRepository creates a new tracking repository
func NewTrackingRepository(db *sql.DB) *TrackingRepository {
	return &TrackingRepository{db: db}
}

// CreateTemplate creates a new tracking template
func (r *TrackingRepository) CreateTemplate(ctx context.Context, t *tracking.FlowTemplate) error {
	query := `
		INSERT INTO tracking_flow_templates (
			id, name, version, previous_version_id, is_active, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.db.ExecContext(ctx, query,
		t.ID, t.Name, t.Version, t.PreviousVersion, t.IsActive, t.CreatedAt, t.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create template: %w", err)
	}
	return nil
}

// GetTemplateByID gets a template by ID
func (r *TrackingRepository) GetTemplateByID(ctx context.Context, id uuid.UUID) (*tracking.FlowTemplate, error) {
	query := `
		SELECT id, name, version, previous_version_id, is_active, created_at, updated_at
		FROM tracking_flow_templates WHERE id = $1
	`
	t := &tracking.FlowTemplate{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&t.ID, &t.Name, &t.Version, &t.PreviousVersion, &t.IsActive, &t.CreatedAt, &t.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, common.NewNotFoundError("Template")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get template: %w", err)
	}
	return t, nil
}

// UpdateTemplate updates a template
func (r *TrackingRepository) UpdateTemplate(ctx context.Context, t *tracking.FlowTemplate) error {
	query := `
		UPDATE tracking_flow_templates SET 
			name = $2, is_active = $3, updated_at = $4
		WHERE id = $1
	`
	result, err := r.db.ExecContext(ctx, query, t.ID, t.Name, t.IsActive, t.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to update template: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return common.NewNotFoundError("Template")
	}
	return nil
}

// ListTemplates lists templates with filtering and pagination
func (r *TrackingRepository) ListTemplates(ctx context.Context, filter tracking.TemplateFilter, pagination common.Pagination) (*common.PaginatedResult[tracking.FlowTemplate], error) {
	baseQuery := `
		SELECT id, name, version, previous_version_id, is_active, created_at, updated_at
		FROM tracking_flow_templates WHERE 1=1
	`

	var args []any
	argNum := 1
	whereClause := ""

	if filter.IsActive != nil {
		whereClause += fmt.Sprintf(" AND is_active = $%d", argNum)
		args = append(args, *filter.IsActive)
		argNum++
	}

	if filter.Name != nil {
		whereClause += fmt.Sprintf(" AND name ILIKE $%d", argNum)
		args = append(args, "%"+*filter.Name+"%")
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

	query := baseQuery + whereClause + " ORDER BY name, version DESC LIMIT $" + fmt.Sprint(argNum)
	args = append(args, pagination.Limit+1)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list templates: %w", err)
	}
	defer rows.Close()

	var templates []tracking.FlowTemplate
	for rows.Next() {
		var t tracking.FlowTemplate
		if err := rows.Scan(
			&t.ID, &t.Name, &t.Version, &t.PreviousVersion, &t.IsActive, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan template: %w", err)
		}
		templates = append(templates, t)
	}

	hasMore := len(templates) > pagination.Limit
	if hasMore {
		templates = templates[:pagination.Limit]
	}

	var nextCursor *string
	if hasMore && len(templates) > 0 {
		last := templates[len(templates)-1]
		cursor := common.EncodeCursor(last.ID.String(), last.CreatedAt)
		nextCursor = &cursor
	}

	return &common.PaginatedResult[tracking.FlowTemplate]{
		Items:      templates,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

// CreateStep creates a template step
func (r *TrackingRepository) CreateStep(ctx context.Context, s *tracking.TemplateStep) error {
	query := `
		INSERT INTO tracking_template_steps (
			id, template_id, name, description, sort_order, is_milestone, notify_user, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.db.ExecContext(ctx, query,
		s.ID, s.TemplateID, s.Name, s.Description, s.SortOrder, s.IsMilestone, s.NotifyUser, s.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create step: %w", err)
	}
	return nil
}

// GetStepsByTemplateID gets steps by template ID
func (r *TrackingRepository) GetStepsByTemplateID(ctx context.Context, templateID uuid.UUID) ([]tracking.TemplateStep, error) {
	query := `
		SELECT id, template_id, name, description, sort_order, is_milestone, notify_user, created_at
		FROM tracking_template_steps WHERE template_id = $1 ORDER BY sort_order
	`
	rows, err := r.db.QueryContext(ctx, query, templateID)
	if err != nil {
		return nil, fmt.Errorf("failed to get steps: %w", err)
	}
	defer rows.Close()

	var steps []tracking.TemplateStep
	for rows.Next() {
		var s tracking.TemplateStep
		if err := rows.Scan(
			&s.ID, &s.TemplateID, &s.Name, &s.Description, &s.SortOrder, &s.IsMilestone, &s.NotifyUser, &s.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan step: %w", err)
		}
		steps = append(steps, s)
	}
	return steps, nil
}

// SetOrderTemplate sets the tracking template for an order
func (r *TrackingRepository) SetOrderTemplate(ctx context.Context, orderID, templateID uuid.UUID) error {
	query := `UPDATE orders SET tracking_template_id = $2, updated_at = $3 WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, orderID, templateID, time.Now())
	if err != nil {
		return fmt.Errorf("failed to set order template: %w", err)
	}
	return nil
}

// CreateOrderStepStatus creates an order step status
func (r *TrackingRepository) CreateOrderStepStatus(ctx context.Context, s *tracking.OrderStepStatus) error {
	query := `
		INSERT INTO order_step_statuses (
			id, order_id, template_step_id, status, notes, completed_at, completed_by, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.db.ExecContext(ctx, query,
		s.ID, s.OrderID, s.TemplateStepID, s.Status, s.Notes, s.CompletedAt, s.CompletedBy, s.CreatedAt, s.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create order step status: %w", err)
	}
	return nil
}

// GetOrderStepStatus gets an order step status by ID
func (r *TrackingRepository) GetOrderStepStatus(ctx context.Context, id uuid.UUID) (*tracking.OrderStepStatus, error) {
	query := `
		SELECT id, order_id, template_step_id, status, notes, completed_at, completed_by, created_at, updated_at
		FROM order_step_statuses WHERE id = $1
	`
	s := &tracking.OrderStepStatus{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&s.ID, &s.OrderID, &s.TemplateStepID, &s.Status, &s.Notes, &s.CompletedAt, &s.CompletedBy, &s.CreatedAt, &s.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, common.NewNotFoundError("Step status")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get order step status: %w", err)
	}
	return s, nil
}

// UpdateOrderStepStatus updates an order step status
func (r *TrackingRepository) UpdateOrderStepStatus(ctx context.Context, s *tracking.OrderStepStatus) error {
	query := `
		UPDATE order_step_statuses SET 
			status = $2, notes = $3, completed_at = $4, completed_by = $5, updated_at = $6
		WHERE id = $1
	`
	result, err := r.db.ExecContext(ctx, query,
		s.ID, s.Status, s.Notes, s.CompletedAt, s.CompletedBy, s.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to update order step status: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return common.NewNotFoundError("Step status")
	}
	return nil
}

// GetOrderTimeline gets the complete timeline for an order
func (r *TrackingRepository) GetOrderTimeline(ctx context.Context, orderID uuid.UUID) (*tracking.OrderTimeline, error) {
	query := `
		SELECT oss.id, oss.order_id, oss.template_step_id, oss.status, oss.notes,
		       oss.completed_at, oss.completed_by, oss.created_at, oss.updated_at,
		       ts.name, ts.description, ts.sort_order, ts.is_milestone, ts.notify_user
		FROM order_step_statuses oss
		JOIN tracking_template_steps ts ON ts.id = oss.template_step_id
		WHERE oss.order_id = $1
		ORDER BY ts.sort_order
	`
	rows, err := r.db.QueryContext(ctx, query, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get order timeline: %w", err)
	}
	defer rows.Close()

	var steps []tracking.OrderStepStatus
	for rows.Next() {
		var s tracking.OrderStepStatus
		var step tracking.TemplateStep
		if err := rows.Scan(
			&s.ID, &s.OrderID, &s.TemplateStepID, &s.Status, &s.Notes,
			&s.CompletedAt, &s.CompletedBy, &s.CreatedAt, &s.UpdatedAt,
			&step.Name, &step.Description, &step.SortOrder, &step.IsMilestone, &step.NotifyUser,
		); err != nil {
			return nil, fmt.Errorf("failed to scan order step: %w", err)
		}
		s.Step = &step
		steps = append(steps, s)
	}

	return &tracking.OrderTimeline{
		OrderID: orderID,
		Steps:   steps,
	}, nil
}
