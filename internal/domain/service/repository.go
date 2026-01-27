package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/sawaa/backend/internal/domain/common"
)

// Repository defines the service data access interface
type Repository interface {
	// Service CRUD
	Create(ctx context.Context, service *Service) error
	GetByID(ctx context.Context, id uuid.UUID) (*Service, error)
	GetByIDWithImages(ctx context.Context, id uuid.UUID) (*Service, error)
	Update(ctx context.Context, service *Service) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, filter ServiceFilter, pagination common.Pagination) (*common.PaginatedResult[Service], error)
	ListActive(ctx context.Context, pagination common.Pagination) (*common.PaginatedResult[Service], error)

	// Image operations
	AddImage(ctx context.Context, image *ServiceImage) error
	GetImages(ctx context.Context, serviceID uuid.UUID) ([]ServiceImage, error)
	DeleteImage(ctx context.Context, id uuid.UUID) error
	ReorderImages(ctx context.Context, serviceID uuid.UUID, imageIDs []uuid.UUID) error
}
