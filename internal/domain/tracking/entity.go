package tracking

import (
	"time"

	"github.com/google/uuid"
)

// FlowTemplate represents a versioned tracking template
type FlowTemplate struct {
	ID              uuid.UUID  `json:"id"`
	Name            string     `json:"name"`
	Description     string     `json:"description,omitempty"`
	Version         int        `json:"version"`
	PreviousVersion *uuid.UUID `json:"previous_version_id,omitempty"`
	IsActive        bool       `json:"is_active"`
	CreatedBy       *uuid.UUID `json:"created_by,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	// Steps in this template (populated on fetch)
	Steps []TemplateStep `json:"steps,omitempty"`
}

// TemplateStep represents a step within a template
type TemplateStep struct {
	ID          uuid.UUID `json:"id"`
	TemplateID  uuid.UUID `json:"template_id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	SortOrder   int       `json:"sort_order"`
	IsMilestone bool      `json:"is_milestone"`
	NotifyUser  bool      `json:"notify_user"`
	CreatedAt   time.Time `json:"created_at"`
}

// StepStatus represents the status of an order step
type StepStatus string

const (
	StepStatusPending    StepStatus = "PENDING"
	StepStatusInProgress StepStatus = "IN_PROGRESS"
	StepStatusCompleted  StepStatus = "COMPLETED"
	StepStatusSkipped    StepStatus = "SKIPPED"
)

// OrderStepStatus represents the status of a step for a specific order
type OrderStepStatus struct {
	ID             uuid.UUID  `json:"id"`
	OrderID        uuid.UUID  `json:"order_id"`
	TemplateStepID uuid.UUID  `json:"template_step_id"`
	Status         StepStatus `json:"status"`
	Notes          string     `json:"notes,omitempty"`
	CompletedAt    *time.Time `json:"completed_at,omitempty"`
	CompletedBy    *uuid.UUID `json:"completed_by,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	// Step details (populated on fetch)
	Step *TemplateStep `json:"step,omitempty"`
}

// OrderTimeline represents the complete timeline for an order
type OrderTimeline struct {
	OrderID         uuid.UUID         `json:"order_id"`
	TemplateName    string            `json:"template_name"`
	TemplateVersion int               `json:"template_version"`
	Steps           []OrderStepStatus `json:"steps"`
	ProgressPercent int               `json:"progress_percent"`
}

// CreateTemplateInput represents input for creating a template
type CreateTemplateInput struct {
	Name        string            `json:"name" validate:"required,min=2,max=255"`
	Description string            `json:"description" validate:"omitempty,max=1000"`
	Steps       []CreateStepInput `json:"steps" validate:"required,min=1,max=20,dive"`
}

// CreateStepInput represents input for creating a step
type CreateStepInput struct {
	Name        string `json:"name" validate:"required,min=2,max=255"`
	Description string `json:"description" validate:"omitempty,max=500"`
	IsMilestone bool   `json:"is_milestone"`
	NotifyUser  bool   `json:"notify_user"`
}

// UpdateStepStatusInput represents input for updating a step's status
type UpdateStepStatusInput struct {
	Status StepStatus `json:"status" validate:"required,oneof=PENDING IN_PROGRESS COMPLETED SKIPPED"`
	Notes  string     `json:"notes" validate:"omitempty,max=500"`
}

// TemplateFilter for listing templates
type TemplateFilter struct {
	IsActive *bool
	Name     *string
}
