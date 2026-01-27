package order

import (
	"time"

	"github.com/google/uuid"
)

// Status represents the order status in the state machine
type Status string

const (
	StatusDraft              Status = "DRAFT"
	StatusSubmitted          Status = "SUBMITTED"
	StatusPaymentRequired    Status = "PAYMENT_REQUIRED"
	StatusPaymentUnderReview Status = "PAYMENT_UNDER_REVIEW"
	StatusPaymentRejected    Status = "PAYMENT_REJECTED"
	StatusPaymentConfirmed   Status = "PAYMENT_CONFIRMED"
	StatusSentToAgent        Status = "SENT_TO_AGENT"
	StatusInProcess          Status = "IN_PROCESS"
	StatusApproved           Status = "APPROVED"
	StatusVisaIssued         Status = "VISA_ISSUED"
	StatusDelivered          Status = "DELIVERED"
	StatusCancelled          Status = "CANCELLED"
	StatusExpired            Status = "EXPIRED"
)

// Order represents a visa/travel order
type Order struct {
	ID                   uuid.UUID  `json:"id"`
	UserID               uuid.UUID  `json:"user_id"`
	ServiceID            uuid.UUID  `json:"service_id"`
	Status               Status     `json:"status"`
	TotalAmountPiastres  int64      `json:"total_amount_piastres"`
	WalletAmountPiastres int64      `json:"wallet_amount_piastres"`
	BankAmountPiastres   int64      `json:"bank_amount_piastres"`
	PaymentDeadline      *time.Time `json:"payment_deadline,omitempty"`
	Notes                string     `json:"notes,omitempty"`
	AdminNotes           string     `json:"admin_notes,omitempty"`
	TemplateVersionID    *uuid.UUID `json:"template_version_id,omitempty"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
	SubmittedAt          *time.Time `json:"submitted_at,omitempty"`
	CompletedAt          *time.Time `json:"completed_at,omitempty"`

	// Related entities (populated on fetch)
	Travelers []Traveler `json:"travelers,omitempty"`
	Documents []Document `json:"documents,omitempty"`
}

// Gender type
type Gender string

const (
	GenderMale   Gender = "MALE"
	GenderFemale Gender = "FEMALE"
)

// Traveler represents a person traveling on the order
type Traveler struct {
	ID             uuid.UUID `json:"id"`
	OrderID        uuid.UUID `json:"order_id"`
	FullName       string    `json:"full_name"`
	Nationality    string    `json:"nationality"`
	PassportNo     string    `json:"passport_no"`
	PassportExpiry time.Time `json:"passport_expiry"`
	DateOfBirth    time.Time `json:"date_of_birth"`
	Gender         Gender    `json:"gender"`
	Notes          string    `json:"notes,omitempty"`
	SortOrder      int       `json:"sort_order"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// DocumentCategory represents document types
type DocumentCategory string

const (
	DocCategoryPassport   DocumentCategory = "PASSPORT"
	DocCategoryPhoto      DocumentCategory = "PHOTO"
	DocCategoryVisaForm   DocumentCategory = "VISA_FORM"
	DocCategorySupporting DocumentCategory = "SUPPORTING"
	DocCategoryOther      DocumentCategory = "OTHER"
)

// Document represents an uploaded document for an order
type Document struct {
	ID          uuid.UUID        `json:"id"`
	OrderID     uuid.UUID        `json:"order_id"`
	TravelerID  *uuid.UUID       `json:"traveler_id,omitempty"`
	Category    DocumentCategory `json:"category"`
	FileKey     string           `json:"-"` // Never expose S3 key
	FileName    string           `json:"file_name"`
	FileSize    int              `json:"file_size"`
	ContentType string           `json:"content_type"`
	FileHash    string           `json:"-"`
	CreatedAt   time.Time        `json:"created_at"`

	// Presigned URL for download (populated on request)
	DownloadURL string `json:"download_url,omitempty"`
}

// CreateOrderInput represents input for creating a new order
type CreateOrderInput struct {
	ServiceID uuid.UUID             `json:"service_id" validate:"required"`
	Notes     string                `json:"notes" validate:"omitempty,max=2000"`
	Travelers []CreateTravelerInput `json:"travelers" validate:"required,min=1,max=10,dive"`
}

// CreateTravelerInput represents input for adding a traveler
type CreateTravelerInput struct {
	FullName       string `json:"full_name" validate:"required,min=2,max=255"`
	Nationality    string `json:"nationality" validate:"required,min=2,max=100"`
	PassportNo     string `json:"passport_no" validate:"required,min=5,max=50"`
	PassportExpiry string `json:"passport_expiry" validate:"required"` // ISO date
	DateOfBirth    string `json:"date_of_birth" validate:"required"`   // ISO date
	Gender         Gender `json:"gender" validate:"required,oneof=MALE FEMALE"`
	Notes          string `json:"notes" validate:"omitempty,max=500"`
}

// OrderFilter for listing orders
type OrderFilter struct {
	UserID    *uuid.UUID
	Status    *Status
	ServiceID *uuid.UUID
	Search    *string // Search in notes, traveler names
	DateFrom  *time.Time
	DateTo    *time.Time
}

// IsTerminal checks if status is a terminal state
func (s Status) IsTerminal() bool {
	return s == StatusDelivered || s == StatusCancelled || s == StatusExpired
}

// IsPendingPayment checks if order is awaiting payment
func (s Status) IsPendingPayment() bool {
	return s == StatusPaymentRequired || s == StatusPaymentRejected
}

// CanUploadReceipt checks if receipt upload is allowed
func (s Status) CanUploadReceipt() bool {
	return s == StatusPaymentRequired || s == StatusPaymentRejected
}
