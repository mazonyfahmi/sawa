package tracking

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"github.com/sawaa/backend/internal/domain/audit"
	"github.com/sawaa/backend/internal/domain/common"
	"github.com/sawaa/backend/internal/domain/order"
	domaintracking "github.com/sawaa/backend/internal/domain/tracking"
)

// Service handles tracking business logic
type Service struct {
	trackingRepo domaintracking.Repository
	orderRepo    order.Repository
	auditRepo    audit.Repository
}

// NewService creates a new tracking service
func NewService(
	trackingRepo domaintracking.Repository,
	orderRepo order.Repository,
	auditRepo audit.Repository,
) *Service {
	return &Service{
		trackingRepo: trackingRepo,
		orderRepo:    orderRepo,
		auditRepo:    auditRepo,
	}
}

// ListTemplates lists tracking templates
func (s *Service) ListTemplates(ctx context.Context, filter domaintracking.TemplateFilter, pagination common.Pagination) (*common.PaginatedResult[domaintracking.FlowTemplate], error) {
	return s.trackingRepo.ListTemplates(ctx, filter, pagination)
}

// TemplateWithSteps contains template and its steps
type TemplateWithSteps struct {
	Template *domaintracking.FlowTemplate  `json:"template"`
	Steps    []domaintracking.TemplateStep `json:"steps"`
}

// GetTemplateWithSteps gets a template with its steps
func (s *Service) GetTemplateWithSteps(ctx context.Context, templateID uuid.UUID) (*TemplateWithSteps, error) {
	template, err := s.trackingRepo.GetTemplateByID(ctx, templateID)
	if err != nil {
		return nil, common.NewNotFoundError("Template")
	}

	steps, err := s.trackingRepo.GetStepsByTemplateID(ctx, templateID)
	if err != nil {
		return nil, common.NewInternalError(err)
	}

	return &TemplateWithSteps{
		Template: template,
		Steps:    steps,
	}, nil
}

// CreateTemplate creates a new tracking template
func (s *Service) CreateTemplate(ctx context.Context, input domaintracking.CreateTemplateInput, adminID uuid.UUID) (*domaintracking.FlowTemplate, error) {
	template := &domaintracking.FlowTemplate{
		ID:        uuid.New(),
		Name:      input.Name,
		Version:   1,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Create template
	if err := s.trackingRepo.CreateTemplate(ctx, template); err != nil {
		return nil, common.NewInternalError(err)
	}

	// Create steps
	for i, stepInput := range input.Steps {
		step := &domaintracking.TemplateStep{
			ID:          uuid.New(),
			TemplateID:  template.ID,
			Name:        stepInput.Name,
			Description: stepInput.Description,
			SortOrder:   i,
			IsMilestone: stepInput.IsMilestone,
			NotifyUser:  stepInput.NotifyUser,
			CreatedAt:   time.Now(),
		}
		if err := s.trackingRepo.CreateStep(ctx, step); err != nil {
			return nil, common.NewInternalError(err)
		}
	}

	// Audit log
	s.logAudit(ctx, &adminID, audit.ActionCreate, "tracking_template", &template.ID, nil, template)

	return template, nil
}

// CreateNewVersion creates a new version of a template
func (s *Service) CreateNewVersion(ctx context.Context, oldTemplateID uuid.UUID, input domaintracking.CreateTemplateInput, adminID uuid.UUID) (*domaintracking.FlowTemplate, error) {
	// Get old template
	oldTemplate, err := s.trackingRepo.GetTemplateByID(ctx, oldTemplateID)
	if err != nil {
		return nil, common.NewNotFoundError("Template")
	}

	newTemplate := &domaintracking.FlowTemplate{
		ID:              uuid.New(),
		Name:            input.Name,
		Version:         oldTemplate.Version + 1,
		PreviousVersion: &oldTemplateID,
		IsActive:        true,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	// Deactivate old template
	oldTemplate.IsActive = false
	oldTemplate.UpdatedAt = time.Now()
	if err := s.trackingRepo.UpdateTemplate(ctx, oldTemplate); err != nil {
		return nil, common.NewInternalError(err)
	}

	// Create new template
	if err := s.trackingRepo.CreateTemplate(ctx, newTemplate); err != nil {
		return nil, common.NewInternalError(err)
	}

	// Create steps
	for i, stepInput := range input.Steps {
		step := &domaintracking.TemplateStep{
			ID:          uuid.New(),
			TemplateID:  newTemplate.ID,
			Name:        stepInput.Name,
			Description: stepInput.Description,
			SortOrder:   i,
			IsMilestone: stepInput.IsMilestone,
			NotifyUser:  stepInput.NotifyUser,
			CreatedAt:   time.Now(),
		}
		if err := s.trackingRepo.CreateStep(ctx, step); err != nil {
			return nil, common.NewInternalError(err)
		}
	}

	// Audit log
	s.logAudit(ctx, &adminID, audit.ActionCreate, "tracking_template", &newTemplate.ID, oldTemplateID, newTemplate)

	return newTemplate, nil
}

// DeactivateTemplate deactivates a template
func (s *Service) DeactivateTemplate(ctx context.Context, templateID uuid.UUID) error {
	template, err := s.trackingRepo.GetTemplateByID(ctx, templateID)
	if err != nil {
		return common.NewNotFoundError("Template")
	}

	template.IsActive = false
	template.UpdatedAt = time.Now()

	if err := s.trackingRepo.UpdateTemplate(ctx, template); err != nil {
		return common.NewInternalError(err)
	}

	return nil
}

// ApplyTemplateToOrder applies a template to an order
func (s *Service) ApplyTemplateToOrder(ctx context.Context, orderID, templateID uuid.UUID) (*domaintracking.OrderTimeline, error) {
	// Verify order exists
	_, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return nil, common.NewNotFoundError("Order")
	}

	// Get steps
	steps, err := s.trackingRepo.GetStepsByTemplateID(ctx, templateID)
	if err != nil {
		return nil, common.NewInternalError(err)
	}

	// Update order with template
	if err := s.trackingRepo.SetOrderTemplate(ctx, orderID, templateID); err != nil {
		return nil, common.NewInternalError(err)
	}

	// Create step statuses
	for _, step := range steps {
		status := &domaintracking.OrderStepStatus{
			ID:             uuid.New(),
			OrderID:        orderID,
			TemplateStepID: step.ID,
			Status:         domaintracking.StepStatusPending,
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		}
		if err := s.trackingRepo.CreateOrderStepStatus(ctx, status); err != nil {
			return nil, common.NewInternalError(err)
		}
	}

	// Return timeline
	return s.trackingRepo.GetOrderTimeline(ctx, orderID)
}

// UpdateStepStatus updates a step status for an order
func (s *Service) UpdateStepStatus(ctx context.Context, stepStatusID uuid.UUID, status domaintracking.StepStatus, notes string, adminID uuid.UUID) error {
	stepStatus, err := s.trackingRepo.GetOrderStepStatus(ctx, stepStatusID)
	if err != nil {
		return common.NewNotFoundError("Step status")
	}

	oldStatus := stepStatus.Status

	stepStatus.Status = status
	stepStatus.Notes = notes
	stepStatus.UpdatedAt = time.Now()

	if status == domaintracking.StepStatusCompleted {
		now := time.Now()
		stepStatus.CompletedAt = &now
		stepStatus.CompletedBy = &adminID
	}

	if err := s.trackingRepo.UpdateOrderStepStatus(ctx, stepStatus); err != nil {
		return common.NewInternalError(err)
	}

	// Audit log
	s.logAudit(ctx, &adminID, audit.ActionStatusChange, "order_step_status", &stepStatusID, oldStatus, status)

	return nil
}

func (s *Service) logAudit(ctx context.Context, userID *uuid.UUID, action, entityType string, entityID *uuid.UUID, oldValues, newValues any) {
	logEntry := &audit.Log{
		ID:         uuid.New(),
		UserID:     userID,
		Action:     action,
		EntityType: entityType,
		EntityID:   entityID,
		OldValues:  oldValues,
		NewValues:  newValues,
		CreatedAt:  time.Now(),
	}

	if err := s.auditRepo.Create(ctx, logEntry); err != nil {
		log.Warn().Err(err).Msg("Failed to create audit log")
	}
}
