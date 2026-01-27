package order

import (
	"testing"
)

func TestStateMachine_CanTransition(t *testing.T) {
	sm := NewStateMachine()

	tests := []struct {
		name     string
		from     Status
		to       Status
		expected bool
	}{
		// Valid transitions
		{"DRAFT to SUBMITTED", StatusDraft, StatusSubmitted, true},
		{"DRAFT to CANCELLED", StatusDraft, StatusCancelled, true},
		{"SUBMITTED to PAYMENT_REQUIRED", StatusSubmitted, StatusPaymentRequired, true},
		{"PAYMENT_REQUIRED to PAYMENT_UNDER_REVIEW", StatusPaymentRequired, StatusPaymentUnderReview, true},
		{"PAYMENT_REQUIRED to EXPIRED", StatusPaymentRequired, StatusExpired, true},
		{"PAYMENT_REQUIRED to CANCELLED", StatusPaymentRequired, StatusCancelled, true},
		{"PAYMENT_UNDER_REVIEW to PAYMENT_CONFIRMED", StatusPaymentUnderReview, StatusPaymentConfirmed, true},
		{"PAYMENT_UNDER_REVIEW to PAYMENT_REJECTED", StatusPaymentUnderReview, StatusPaymentRejected, true},
		{"PAYMENT_REJECTED to PAYMENT_UNDER_REVIEW", StatusPaymentRejected, StatusPaymentUnderReview, true},
		{"PAYMENT_REJECTED to EXPIRED", StatusPaymentRejected, StatusExpired, true},
		{"PAYMENT_CONFIRMED to SENT_TO_AGENT", StatusPaymentConfirmed, StatusSentToAgent, true},
		{"SENT_TO_AGENT to IN_PROCESS", StatusSentToAgent, StatusInProcess, true},
		{"IN_PROCESS to APPROVED", StatusInProcess, StatusApproved, true},
		{"APPROVED to VISA_ISSUED", StatusApproved, StatusVisaIssued, true},
		{"VISA_ISSUED to DELIVERED", StatusVisaIssued, StatusDelivered, true},

		// Invalid transitions
		{"DRAFT to PAYMENT_REQUIRED (skip)", StatusDraft, StatusPaymentRequired, false},
		{"DRAFT to DELIVERED (skip many)", StatusDraft, StatusDelivered, false},
		{"SUBMITTED to CANCELLED (not allowed)", StatusSubmitted, StatusCancelled, false},
		{"PAYMENT_UNDER_REVIEW to EXPIRED (must reject first)", StatusPaymentUnderReview, StatusExpired, false},
		{"DELIVERED to anything (terminal)", StatusDelivered, StatusCancelled, false},
		{"CANCELLED to anything (terminal)", StatusCancelled, StatusDraft, false},
		{"EXPIRED to anything (terminal)", StatusExpired, StatusPaymentRequired, false},
		{"Random invalid", StatusApproved, StatusDraft, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := sm.CanTransition(tt.from, tt.to)
			if result != tt.expected {
				t.Errorf("CanTransition(%s, %s) = %v, expected %v", tt.from, tt.to, result, tt.expected)
			}
		})
	}
}

func TestStateMachine_ValidateTransition(t *testing.T) {
	sm := NewStateMachine()

	tests := []struct {
		name      string
		from      Status
		to        Status
		expectErr bool
	}{
		{"Valid: DRAFT to SUBMITTED", StatusDraft, StatusSubmitted, false},
		{"Valid: Same status", StatusDraft, StatusDraft, false},
		{"Invalid: DRAFT to DELIVERED", StatusDraft, StatusDelivered, true},
		{"Invalid: Terminal state DELIVERED", StatusDelivered, StatusCancelled, true},
		{"Invalid: Terminal state EXPIRED", StatusExpired, StatusDraft, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := sm.ValidateTransition(tt.from, tt.to)
			hasErr := err != nil
			if hasErr != tt.expectErr {
				t.Errorf("ValidateTransition(%s, %s) error = %v, expectErr %v", tt.from, tt.to, err, tt.expectErr)
			}
		})
	}
}

func TestStateMachine_WorkflowScenarios(t *testing.T) {
	sm := NewStateMachine()

	t.Run("Happy path: Order completion", func(t *testing.T) {
		order := &Order{Status: StatusDraft}

		// Submit order
		if err := sm.TransitionToSubmitted(order); err != nil {
			t.Fatalf("TransitionToSubmitted failed: %v", err)
		}
		if order.Status != StatusSubmitted {
			t.Errorf("Expected SUBMITTED, got %s", order.Status)
		}

		// Set payment required
		if err := sm.TransitionToPaymentRequired(order); err != nil {
			t.Fatalf("TransitionToPaymentRequired failed: %v", err)
		}
		if order.Status != StatusPaymentRequired {
			t.Errorf("Expected PAYMENT_REQUIRED, got %s", order.Status)
		}

		// Upload receipt
		if err := sm.TransitionToPaymentUnderReview(order); err != nil {
			t.Fatalf("TransitionToPaymentUnderReview failed: %v", err)
		}
		if order.Status != StatusPaymentUnderReview {
			t.Errorf("Expected PAYMENT_UNDER_REVIEW, got %s", order.Status)
		}

		// Approve payment
		if err := sm.TransitionToPaymentConfirmed(order); err != nil {
			t.Fatalf("TransitionToPaymentConfirmed failed: %v", err)
		}
		if order.Status != StatusPaymentConfirmed {
			t.Errorf("Expected PAYMENT_CONFIRMED, got %s", order.Status)
		}
	})

	t.Run("Rejection and re-upload path", func(t *testing.T) {
		order := &Order{Status: StatusPaymentUnderReview}

		// Reject payment
		if err := sm.TransitionToPaymentRejected(order); err != nil {
			t.Fatalf("TransitionToPaymentRejected failed: %v", err)
		}
		if order.Status != StatusPaymentRejected {
			t.Errorf("Expected PAYMENT_REJECTED, got %s", order.Status)
		}

		// Re-upload receipt
		if err := sm.TransitionToPaymentUnderReview(order); err != nil {
			t.Fatalf("TransitionToPaymentUnderReview after rejection failed: %v", err)
		}
		if order.Status != StatusPaymentUnderReview {
			t.Errorf("Expected PAYMENT_UNDER_REVIEW, got %s", order.Status)
		}
	})

	t.Run("Expiration path", func(t *testing.T) {
		order := &Order{Status: StatusPaymentRequired}

		if err := sm.TransitionToExpired(order); err != nil {
			t.Fatalf("TransitionToExpired failed: %v", err)
		}
		if order.Status != StatusExpired {
			t.Errorf("Expected EXPIRED, got %s", order.Status)
		}

		// Cannot transition from expired
		err := sm.TransitionToPaymentUnderReview(order)
		if err == nil {
			t.Error("Expected error when transitioning from EXPIRED")
		}
	})

	t.Run("Cancellation from various states", func(t *testing.T) {
		cancelableStates := []Status{
			StatusDraft,
			StatusPaymentRequired,
			StatusPaymentRejected,
			StatusPaymentConfirmed,
			StatusSentToAgent,
			StatusInProcess,
			StatusApproved,
		}

		for _, state := range cancelableStates {
			order := &Order{Status: state}
			if err := sm.TransitionToCancelled(order); err != nil {
				t.Errorf("TransitionToCancelled from %s should succeed: %v", state, err)
			}
			if order.Status != StatusCancelled {
				t.Errorf("Expected CANCELLED after cancel from %s, got %s", state, order.Status)
			}
		}
	})

	t.Run("Cannot cancel from terminal states", func(t *testing.T) {
		terminalStates := []Status{StatusDelivered, StatusCancelled, StatusExpired}

		for _, state := range terminalStates {
			order := &Order{Status: state}
			err := sm.TransitionToCancelled(order)
			if err == nil {
				t.Errorf("TransitionToCancelled from terminal state %s should fail", state)
			}
		}
	})
}

func TestStatus_IsTerminal(t *testing.T) {
	terminalStatuses := []Status{StatusDelivered, StatusCancelled, StatusExpired}
	nonTerminalStatuses := []Status{
		StatusDraft, StatusSubmitted, StatusPaymentRequired,
		StatusPaymentUnderReview, StatusPaymentRejected, StatusPaymentConfirmed,
		StatusSentToAgent, StatusInProcess, StatusApproved, StatusVisaIssued,
	}

	for _, s := range terminalStatuses {
		if !s.IsTerminal() {
			t.Errorf("%s should be terminal", s)
		}
	}

	for _, s := range nonTerminalStatuses {
		if s.IsTerminal() {
			t.Errorf("%s should not be terminal", s)
		}
	}
}

func TestStatus_CanUploadReceipt(t *testing.T) {
	canUpload := []Status{StatusPaymentRequired, StatusPaymentRejected}
	cannotUpload := []Status{
		StatusDraft, StatusSubmitted, StatusPaymentUnderReview,
		StatusPaymentConfirmed, StatusSentToAgent, StatusDelivered,
	}

	for _, s := range canUpload {
		if !s.CanUploadReceipt() {
			t.Errorf("%s should allow receipt upload", s)
		}
	}

	for _, s := range cannotUpload {
		if s.CanUploadReceipt() {
			t.Errorf("%s should not allow receipt upload", s)
		}
	}
}
