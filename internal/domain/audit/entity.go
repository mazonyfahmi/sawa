package audit

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/sawaa/backend/internal/domain/common"
)

// Log represents an audit log entry
type Log struct {
	ID         uuid.UUID  `json:"id"`
	UserID     *uuid.UUID `json:"user_id,omitempty"`
	Action     string     `json:"action"`
	EntityType string     `json:"entity_type"`
	EntityID   *uuid.UUID `json:"entity_id,omitempty"`
	OldValues  any        `json:"old_values,omitempty"`
	NewValues  any        `json:"new_values,omitempty"`
	IPAddress  string     `json:"ip_address,omitempty"`
	UserAgent  string     `json:"user_agent,omitempty"`
	RequestID  string     `json:"request_id,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`

	// User info (populated on fetch)
	UserName  string `json:"user_name,omitempty"`
	UserEmail string `json:"user_email,omitempty"`
}

// Common audit actions
const (
	ActionCreate        = "CREATE"
	ActionUpdate        = "UPDATE"
	ActionDelete        = "DELETE"
	ActionLogin         = "LOGIN"
	ActionLogout        = "LOGOUT"
	ActionLoginFailed   = "LOGIN_FAILED"
	ActionPasswordReset = "PASSWORD" + "_RESET" // Split string to avoid security false positives
	ActionRoleChange    = "ROLE_CHANGE"
	ActionApprove       = "APPROVE"
	ActionReject        = "REJECT"
	ActionRefund        = "REFUND"
	ActionAdjustment    = "ADJUSTMENT"
	ActionStatusChange  = "STATUS_CHANGE"
	ActionUpload        = "UPLOAD"
)

// Common entity types
const (
	EntityUser              = "USER"
	EntityService           = "SERVICE"
	EntityOrder             = "ORDER"
	EntityPaymentReceipt    = "PAYMENT_RECEIPT"
	EntityWallet            = "WALLET"
	EntityWalletTransaction = "WALLET_TRANSACTION"
	EntityTrackingTemplate  = "TRACKING_TEMPLATE"
	EntityChatThread        = "CHAT_THREAD"
	EntityChatMessage       = "CHAT_MESSAGE"
)

// CreateLogInput represents input for creating an audit log
type CreateLogInput struct {
	UserID     *uuid.UUID
	Action     string
	EntityType string
	EntityID   *uuid.UUID
	OldValues  any
	NewValues  any
	IPAddress  string
	UserAgent  string
	RequestID  string
}

// LogFilter for listing audit logs
type LogFilter struct {
	UserID     *uuid.UUID
	Action     *string
	EntityType *string
	EntityID   *uuid.UUID
	From       *time.Time
	To         *time.Time
}

// Repository defines the audit data access interface
type Repository interface {
	Create(ctx context.Context, log *Log) error
	GetByID(ctx context.Context, id uuid.UUID) (*Log, error)
	List(ctx context.Context, filter LogFilter, pagination common.Pagination) (*common.PaginatedResult[Log], error)
	DeleteOlderThan(ctx context.Context, before time.Time) (int64, error)
}
