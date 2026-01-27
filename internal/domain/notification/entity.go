package notification

import (
	"time"

	"github.com/google/uuid"
)

// Status represents notification delivery status
type Status string

const (
	StatusPending    Status = "PENDING"
	StatusProcessing Status = "PROCESSING"
	StatusSent       Status = "SENT"
	StatusFailed     Status = "FAILED"
)

// Type represents the type of notification
type Type string

const (
	TypeOrderSubmitted     Type = "ORDER_SUBMITTED"
	TypePaymentRequired    Type = "PAYMENT_REQUIRED"
	TypePaymentApproved    Type = "PAYMENT_APPROVED"
	TypePaymentRejected    Type = "PAYMENT_REJECTED"
	TypeOrderStatusChanged Type = "ORDER_STATUS_CHANGED"
	TypeOrderExpired       Type = "ORDER_EXPIRED"
	TypeChatMessage        Type = "CHAT_MESSAGE"
	TypeWelcome            Type = "WELCOME"
)

// Outbox represents a notification in the outbox table
type Outbox struct {
	ID        uuid.UUID  `json:"id"`
	UserID    uuid.UUID  `json:"user_id"`
	Email     string     `json:"email"`
	Type      Type       `json:"type"`
	Subject   string     `json:"subject"`
	Body      string     `json:"body"`
	Status    Status     `json:"status"`
	Retries   int        `json:"retries"`
	SentAt    *time.Time `json:"sent_at,omitempty"`
	FailedAt  *time.Time `json:"failed_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

// CanRetry checks if notification can be retried
func (o *Outbox) CanRetry() bool {
	return o.Status != StatusSent && o.Retries < 3
}

// CreateNotificationInput represents input for creating a notification
type CreateNotificationInput struct {
	UserID  uuid.UUID
	Type    Type
	Email   string
	Subject string
	Body    string
}

// EmailTemplate represents an email template
type EmailTemplate struct {
	Type    Type
	Subject string
	Body    string
}

// DefaultTemplates returns default email templates
func DefaultTemplates() map[Type]EmailTemplate {
	return map[Type]EmailTemplate{
		TypeOrderSubmitted: {
			Type:    TypeOrderSubmitted,
			Subject: "Order Submitted - SAWAA",
			Body:    "Your order has been submitted successfully. Please proceed with payment within 48 hours.",
		},
		TypePaymentRequired: {
			Type:    TypePaymentRequired,
			Subject: "Payment Required - SAWAA",
			Body:    "Your order requires payment. Please upload your bank transfer receipt within 48 hours.",
		},
		TypePaymentApproved: {
			Type:    TypePaymentApproved,
			Subject: "Payment Approved - SAWAA",
			Body:    "Your payment has been approved. Your order is now being processed.",
		},
		TypePaymentRejected: {
			Type:    TypePaymentRejected,
			Subject: "Payment Rejected - SAWAA",
			Body:    "Your payment was rejected. Please upload a new receipt.",
		},
		TypeOrderExpired: {
			Type:    TypeOrderExpired,
			Subject: "Order Expired - SAWAA",
			Body:    "Your order has expired due to non-payment within the 48-hour window.",
		},
		TypeWelcome: {
			Type:    TypeWelcome,
			Subject: "Welcome to SAWAA",
			Body:    "Welcome to SAWAA! Your account has been created successfully.",
		},
	}
}
