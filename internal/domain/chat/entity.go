package chat

import (
	"time"

	"github.com/google/uuid"
)

// Thread represents a chat conversation
type Thread struct {
	ID               uuid.UUID  `json:"id"`
	UserID           uuid.UUID  `json:"user_id"`
	OrderID          *uuid.UUID `json:"order_id,omitempty"`
	Subject          string     `json:"subject,omitempty"`
	IsClosed         bool       `json:"is_closed"`
	LastMessageAt    time.Time  `json:"last_message_at"`
	UserUnreadCount  int        `json:"user_unread_count"`
	AdminUnreadCount int        `json:"admin_unread_count"`
	UserLastReadAt   *time.Time `json:"user_last_read_at,omitempty"`
	AdminLastReadAt  *time.Time `json:"admin_last_read_at,omitempty"`
	ClosedAt         *time.Time `json:"closed_at,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`

	// User info (populated on fetch)
	UserName  string `json:"user_name,omitempty"`
	UserEmail string `json:"user_email,omitempty"`
}

// Message represents a chat message
type Message struct {
	ID             uuid.UUID `json:"id"`
	ThreadID       uuid.UUID `json:"thread_id"`
	SenderID       uuid.UUID `json:"sender_id"`
	Content        string    `json:"content"`
	IsAdmin        bool      `json:"is_admin"`
	AttachmentKey  string    `json:"-"` // Never expose S3 key
	AttachmentName string    `json:"attachment_name,omitempty"`
	CreatedAt      time.Time `json:"created_at"`

	// Presigned URL for attachment (populated on request)
	AttachmentURL string `json:"attachment_url,omitempty"`

	// Sender info (populated on fetch)
	SenderName string `json:"sender_name,omitempty"`
}

// CreateThreadInput represents input for creating a thread
type CreateThreadInput struct {
	OrderID *uuid.UUID `json:"order_id"`
	Subject string     `json:"subject" validate:"omitempty,max=255"`
	Message string     `json:"message" validate:"required,min=1,max=5000"`
}

// SendMessageInput represents input for sending a message
type SendMessageInput struct {
	ThreadID uuid.UUID `json:"thread_id" validate:"required"`
	Content  string    `json:"content" validate:"required,min=1,max=5000"`
}

// ThreadFilter for listing threads
type ThreadFilter struct {
	UserID         *uuid.UUID
	OrderID        *uuid.UUID
	IsClosed       *bool
	HasUnreadAdmin *bool // For admin: has unread from user
}

// MessageFilter for listing messages
type MessageFilter struct {
	ThreadID *uuid.UUID
	SenderID *uuid.UUID
}
