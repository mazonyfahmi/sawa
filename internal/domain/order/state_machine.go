package order

import (
	"fmt"

	"github.com/sawaa/backend/internal/domain/common"
)

// StateMachine handles order status transitions
type StateMachine struct{}

// NewStateMachine creates a new state machine instance
func NewStateMachine() *StateMachine {
	return &StateMachine{}
}

// allowedTransitions defines valid status transitions
var allowedTransitions = map[Status][]Status{
	StatusDraft:              {StatusSubmitted, StatusCancelled},
	StatusSubmitted:          {StatusPaymentRequired},
	StatusPaymentRequired:    {StatusPaymentUnderReview, StatusExpired, StatusCancelled},
	StatusPaymentUnderReview: {StatusPaymentConfirmed, StatusPaymentRejected},
	StatusPaymentRejected:    {StatusPaymentUnderReview, StatusExpired, StatusCancelled},
	StatusPaymentConfirmed:   {StatusSentToAgent, StatusCancelled},
	StatusSentToAgent:        {StatusInProcess, StatusCancelled},
	StatusInProcess:          {StatusApproved, StatusCancelled},
	StatusApproved:           {StatusVisaIssued, StatusCancelled},
	StatusVisaIssued:         {StatusDelivered},
	StatusDelivered:          {}, // Terminal state
	StatusCancelled:          {}, // Terminal state
	StatusExpired:            {}, // Terminal state
}

// CanTransition checks if a transition from one status to another is allowed
func (sm *StateMachine) CanTransition(from, to Status) bool {
	allowed, exists := allowedTransitions[from]
	if !exists {
		return false
	}
	for _, status := range allowed {
		if status == to {
			return true
		}
	}
	return false
}

// ValidateTransition validates a status transition and returns an error if invalid
func (sm *StateMachine) ValidateTransition(from, to Status) error {
	if from == to {
		return nil // No change is always valid
	}

	if from.IsTerminal() {
		return common.NewInvalidStateError(string(from), string(to))
	}

	if !sm.CanTransition(from, to) {
		return common.NewInvalidStateError(string(from), string(to))
	}

	return nil
}

// GetAllowedTransitions returns all valid next statuses from current status
func (sm *StateMachine) GetAllowedTransitions(from Status) []Status {
	allowed, exists := allowedTransitions[from]
	if !exists {
		return []Status{}
	}
	return allowed
}

// TransitionToSubmitted handles the DRAFT -> SUBMITTED transition
// Returns PAYMENT_REQUIRED as the next automatic status
func (sm *StateMachine) TransitionToSubmitted(order *Order) error {
	if err := sm.ValidateTransition(order.Status, StatusSubmitted); err != nil {
		return err
	}
	order.Status = StatusSubmitted
	return nil
}

// TransitionToPaymentRequired handles SUBMITTED -> PAYMENT_REQUIRED
func (sm *StateMachine) TransitionToPaymentRequired(order *Order) error {
	if err := sm.ValidateTransition(order.Status, StatusPaymentRequired); err != nil {
		return err
	}
	order.Status = StatusPaymentRequired
	return nil
}

// TransitionToPaymentUnderReview handles receipt upload
func (sm *StateMachine) TransitionToPaymentUnderReview(order *Order) error {
	if !order.Status.CanUploadReceipt() {
		return common.NewInvalidStateError(string(order.Status), string(StatusPaymentUnderReview))
	}
	order.Status = StatusPaymentUnderReview
	return nil
}

// TransitionToPaymentConfirmed handles admin approval
func (sm *StateMachine) TransitionToPaymentConfirmed(order *Order) error {
	if err := sm.ValidateTransition(order.Status, StatusPaymentConfirmed); err != nil {
		return err
	}
	order.Status = StatusPaymentConfirmed
	return nil
}

// TransitionToPaymentRejected handles admin rejection
func (sm *StateMachine) TransitionToPaymentRejected(order *Order) error {
	if err := sm.ValidateTransition(order.Status, StatusPaymentRejected); err != nil {
		return err
	}
	order.Status = StatusPaymentRejected
	return nil
}

// TransitionToExpired handles payment window expiration
func (sm *StateMachine) TransitionToExpired(order *Order) error {
	// Can expire from PAYMENT_REQUIRED or PAYMENT_REJECTED
	if order.Status != StatusPaymentRequired && order.Status != StatusPaymentRejected {
		return common.NewInvalidStateError(string(order.Status), string(StatusExpired))
	}
	order.Status = StatusExpired
	return nil
}

// TransitionToCancelled handles cancellation (admin or user based on rules)
func (sm *StateMachine) TransitionToCancelled(order *Order) error {
	if order.Status.IsTerminal() {
		return common.NewInvalidStateError(string(order.Status), string(StatusCancelled))
	}
	if !sm.CanTransition(order.Status, StatusCancelled) {
		return common.NewInvalidStateError(string(order.Status), string(StatusCancelled))
	}
	order.Status = StatusCancelled
	return nil
}

// TransitionToNextProcessingStatus advances order through processing stages
func (sm *StateMachine) TransitionToNextProcessingStatus(order *Order, targetStatus Status) error {
	processingStatuses := []Status{
		StatusSentToAgent,
		StatusInProcess,
		StatusApproved,
		StatusVisaIssued,
		StatusDelivered,
	}

	validTarget := false
	for _, s := range processingStatuses {
		if s == targetStatus {
			validTarget = true
			break
		}
	}

	if !validTarget {
		return fmt.Errorf("invalid processing status: %s", targetStatus)
	}

	if err := sm.ValidateTransition(order.Status, targetStatus); err != nil {
		return err
	}

	order.Status = targetStatus
	return nil
}

// String returns string representation of status for logging
func (s Status) String() string {
	return string(s)
}
