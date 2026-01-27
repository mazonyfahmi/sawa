package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"github.com/sawaa/backend/internal/domain/common"
	"github.com/sawaa/backend/internal/domain/service"
)

// ServiceRepository implements service.Repository for PostgreSQL
type ServiceRepository struct {
	db *sql.DB
}

// NewServiceRepository creates a new service repository
func NewServiceRepository(db *sql.DB) *ServiceRepository {
	return &ServiceRepository{db: db}
}

// Create creates a new service
func (r *ServiceRepository) Create(ctx context.Context, s *service.Service) error {
	reqJSON, _ := json.Marshal(s.Requirements)
	query := `
		INSERT INTO services (
			id, title, country, visa_type, price_piastres, description,
			requirements, active, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err := r.db.ExecContext(ctx, query,
		s.ID, s.Title, s.Country, s.VisaType, s.PricePiastres, s.Description,
		reqJSON, s.Active, s.CreatedAt, s.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create service: %w", err)
	}
	return nil
}

// GetByID gets a service by ID
func (r *ServiceRepository) GetByID(ctx context.Context, id uuid.UUID) (*service.Service, error) {
	query := `
		SELECT id, title, country, visa_type, price_piastres, description,
		       requirements, active, created_at, updated_at
		FROM services WHERE id = $1 AND deleted_at IS NULL
	`
	s := &service.Service{}
	var reqJSON []byte
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&s.ID, &s.Title, &s.Country, &s.VisaType, &s.PricePiastres, &s.Description,
		&reqJSON, &s.Active, &s.CreatedAt, &s.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, common.NewNotFoundError("Service")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get service: %w", err)
	}

	if reqJSON != nil {
		_ = json.Unmarshal(reqJSON, &s.Requirements) // Ignore error - optional field
	}

	// Get images
	images, _ := r.GetImages(ctx, id)
	s.Images = images

	return s, nil
}

// Update updates a service
func (r *ServiceRepository) Update(ctx context.Context, s *service.Service) error {
	reqJSON, _ := json.Marshal(s.Requirements)
	query := `
		UPDATE services SET 
			title = $2, country = $3, visa_type = $4, price_piastres = $5,
			description = $6, requirements = $7, active = $8, updated_at = $9, deleted_at = $10
		WHERE id = $1
	`
	result, err := r.db.ExecContext(ctx, query,
		s.ID, s.Title, s.Country, s.VisaType, s.PricePiastres,
		s.Description, reqJSON, s.Active, s.UpdatedAt, s.DeletedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to update service: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return common.NewNotFoundError("Service")
	}
	return nil
}

// List lists services with filtering and pagination
func (r *ServiceRepository) List(ctx context.Context, filter service.ServiceFilter, pagination common.Pagination) (*common.PaginatedResult[service.Service], error) {
	baseQuery := `
		SELECT id, title, country, visa_type, price_piastres, description,
		       requirements, active, created_at, updated_at
		FROM services WHERE deleted_at IS NULL
	`

	var args []any
	argNum := 1
	whereClause := ""

	if filter.Active != nil {
		whereClause += fmt.Sprintf(" AND active = $%d", argNum)
		args = append(args, *filter.Active)
		argNum++
	}

	if filter.Country != nil {
		whereClause += fmt.Sprintf(" AND country = $%d", argNum)
		args = append(args, *filter.Country)
		argNum++
	}

	if filter.VisaType != nil {
		whereClause += fmt.Sprintf(" AND visa_type = $%d", argNum)
		args = append(args, *filter.VisaType)
		argNum++
	}

	if filter.Search != nil && *filter.Search != "" {
		whereClause += fmt.Sprintf(" AND (title ILIKE $%d OR description ILIKE $%d)", argNum, argNum)
		args = append(args, "%"+*filter.Search+"%")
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

	query := baseQuery + whereClause + " ORDER BY id LIMIT $" + fmt.Sprint(argNum)
	args = append(args, pagination.Limit+1)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list services: %w", err)
	}
	defer rows.Close()

	var services []service.Service
	for rows.Next() {
		var s service.Service
		var reqJSON []byte
		if err := rows.Scan(
			&s.ID, &s.Title, &s.Country, &s.VisaType, &s.PricePiastres, &s.Description,
			&reqJSON, &s.Active, &s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan service: %w", err)
		}
		if reqJSON != nil {
			_ = json.Unmarshal(reqJSON, &s.Requirements) // Ignore error - optional field
		}
		services = append(services, s)
	}

	hasMore := len(services) > pagination.Limit
	if hasMore {
		services = services[:pagination.Limit]
	}

	var nextCursor *string
	if hasMore && len(services) > 0 {
		last := services[len(services)-1]
		cursor := common.EncodeCursor(last.ID.String(), last.CreatedAt)
		nextCursor = &cursor
	}

	return &common.PaginatedResult[service.Service]{
		Items:      services,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

// Delete soft-deletes a service
func (r *ServiceRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE services SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete service: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return common.NewNotFoundError("Service")
	}
	return nil
}

// GetByIDWithImages gets a service by ID with images
func (r *ServiceRepository) GetByIDWithImages(ctx context.Context, id uuid.UUID) (*service.Service, error) {
	return r.GetByID(ctx, id) // GetByID already loads images
}

// ListActive lists active services
func (r *ServiceRepository) ListActive(ctx context.Context, pagination common.Pagination) (*common.PaginatedResult[service.Service], error) {
	active := true
	return r.List(ctx, service.ServiceFilter{Active: &active}, pagination)
}

// AddImage adds an image to a service
func (r *ServiceRepository) AddImage(ctx context.Context, img *service.ServiceImage) error {
	query := `
		INSERT INTO service_images (
			id, service_id, file_key, file_name, file_size, content_type, sort_order, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.db.ExecContext(ctx, query,
		img.ID, img.ServiceID, img.FileKey, img.FileName, img.FileSize, img.ContentType, img.SortOrder, img.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to add image: %w", err)
	}
	return nil
}

// GetImages gets images for a service
func (r *ServiceRepository) GetImages(ctx context.Context, serviceID uuid.UUID) ([]service.ServiceImage, error) {
	query := `
		SELECT id, service_id, file_key, file_name, file_size, content_type, sort_order, created_at
		FROM service_images WHERE service_id = $1 ORDER BY sort_order
	`
	rows, err := r.db.QueryContext(ctx, query, serviceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get images: %w", err)
	}
	defer rows.Close()

	var images []service.ServiceImage
	for rows.Next() {
		var img service.ServiceImage
		if err := rows.Scan(
			&img.ID, &img.ServiceID, &img.FileKey, &img.FileName, &img.FileSize, &img.ContentType, &img.SortOrder, &img.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan image: %w", err)
		}
		images = append(images, img)
	}
	return images, nil
}

// DeleteImage deletes an image
func (r *ServiceRepository) DeleteImage(ctx context.Context, imageID uuid.UUID) error {
	query := `DELETE FROM service_images WHERE id = $1`
	result, err := r.db.ExecContext(ctx, query, imageID)
	if err != nil {
		return fmt.Errorf("failed to delete image: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return common.NewNotFoundError("Image")
	}
	return nil
}

// ReorderImages reorders images for a service
func (r *ServiceRepository) ReorderImages(ctx context.Context, serviceID uuid.UUID, imageIDs []uuid.UUID) error {
	for i, imageID := range imageIDs {
		query := `UPDATE service_images SET sort_order = $1 WHERE id = $2 AND service_id = $3`
		_, err := r.db.ExecContext(ctx, query, i, imageID, serviceID)
		if err != nil {
			return fmt.Errorf("failed to reorder images: %w", err)
		}
	}
	return nil
}

// Ensure pq is imported
var _ = pq.Array
