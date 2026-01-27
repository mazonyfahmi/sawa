package tracking

import (
	"context"

	"github.com/google/uuid"

	"github.com/sawaa/backend/internal/domain/common"
)

// Repository defines the tracking repository interface
type Repository interface {
	// Template operations
	CreateTemplate(ctx context.Context, template *FlowTemplate) error
	GetTemplateByID(ctx context.Context, id uuid.UUID) (*FlowTemplate, error)
	UpdateTemplate(ctx context.Context, template *FlowTemplate) error
	ListTemplates(ctx context.Context, filter TemplateFilter, pagination common.Pagination) (*common.PaginatedResult[FlowTemplate], error)

	// Step operations
	CreateStep(ctx context.Context, step *TemplateStep) error
	GetStepsByTemplateID(ctx context.Context, templateID uuid.UUID) ([]TemplateStep, error)

	// Order tracking operations
	SetOrderTemplate(ctx context.Context, orderID, templateID uuid.UUID) error
	CreateOrderStepStatus(ctx context.Context, status *OrderStepStatus) error
	GetOrderStepStatus(ctx context.Context, id uuid.UUID) (*OrderStepStatus, error)
	UpdateOrderStepStatus(ctx context.Context, status *OrderStepStatus) error
	GetOrderTimeline(ctx context.Context, orderID uuid.UUID) (*OrderTimeline, error)
}
