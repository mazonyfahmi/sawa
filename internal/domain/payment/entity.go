package payment

import (
	"time"

	"github.com/google/uuid"
)

// ReceiptStatus represents the status of a payment receipt
type ReceiptStatus string

const (
	ReceiptStatusPending  ReceiptStatus = "PENDING"
	ReceiptStatusApproved ReceiptStatus = "APPROVED"
	ReceiptStatusRejected ReceiptStatus = "REJECTED"
	ReceiptStatusVoid     ReceiptStatus = "VOID"
)

// Receipt represents a bank transfer receipt
type Receipt struct {
	ID              uuid.UUID     `json:"id"`
	OrderID         uuid.UUID     `json:"order_id"`
	IdempotencyKey  string        `json:"idempotency_key"`
	AmountPiastres  int64         `json:"amount_piastres"`
	FileKey         string        `json:"-"` // Never expose S3 key
	FileName        string        `json:"file_name,omitempty"`
	FileSize        int           `json:"file_size,omitempty"`
	ContentType     string        `json:"content_type,omitempty"`
	FileHash        string        `json:"-"`
	Status          ReceiptStatus `json:"status"`
	ReviewedBy      *uuid.UUID    `json:"reviewed_by,omitempty"`
	RejectionReason string        `json:"rejection_reason,omitempty"`
	CreatedAt       time.Time     `json:"created_at"`
	ReviewedAt      *time.Time    `json:"reviewed_at,omitempty"`

	// Presigned URL for viewing (populated on request)
	ViewURL string `json:"view_url,omitempty"`
}

// AmountSDG returns the amount in SDG for display
func (r *Receipt) AmountSDG() float64 {
	return float64(r.AmountPiastres) / 100.0
}

// IsPending checks if receipt is awaiting review
func (r *Receipt) IsPending() bool {
	return r.Status == ReceiptStatusPending
}

// UploadReceiptInput represents input for uploading a receipt
type UploadReceiptInput struct {
	OrderID        uuid.UUID `json:"order_id" validate:"required"`
	IdempotencyKey string    `json:"idempotency_key" validate:"required,min=10,max=255"`
	AmountSDG      float64   `json:"amount_sdg" validate:"required,gt=0"`
	FileName       string    `json:"file_name" validate:"required,max=255"`
	ContentType    string    `json:"content_type" validate:"required,oneof=image/jpeg image/png image/jpg application/pdf"`
	FileSize       int       `json:"file_size" validate:"required,gt=0,lte=10485760"` // Max 10MB
}

// ToPiastres converts SDG to piastres
func (u *UploadReceiptInput) ToPiastres() int64 {
	return int64(u.AmountSDG * 100)
}

// ApproveReceiptInput represents input for approving a receipt
type ApproveReceiptInput struct {
	ReceiptID      uuid.UUID  `json:"receipt_id" validate:"required"`
	CreditToWallet bool       `json:"credit_to_wallet"`  // Credit to wallet or apply to order
	ApplyToOrderID *uuid.UUID `json:"apply_to_order_id"` // If applying directly to order
}

// RejectReceiptInput represents input for rejecting a receipt
type RejectReceiptInput struct {
	ReceiptID uuid.UUID `json:"receipt_id" validate:"required"`
	Reason    string    `json:"reason" validate:"required,min=10,max=500"`
}

// ReceiptFilter for listing receipts
type ReceiptFilter struct {
	OrderID *uuid.UUID
	Status  *ReceiptStatus
	UserID  *uuid.UUID // Filter by order's user
}

// MaxReceiptsPerOrder is the maximum number of receipts allowed per order
const MaxReceiptsPerOrder = 3
