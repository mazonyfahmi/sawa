package chat

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"github.com/sawaa/backend/internal/domain/audit"
	domainchat "github.com/sawaa/backend/internal/domain/chat"
	"github.com/sawaa/backend/internal/domain/common"
)

// Service handles chat business logic
type Service struct {
	chatRepo  domainchat.Repository
	auditRepo audit.Repository
}

// NewService creates a new chat service
func NewService(
	chatRepo domainchat.Repository,
	auditRepo audit.Repository,
) *Service {
	return &Service{
		chatRepo:  chatRepo,
		auditRepo: auditRepo,
	}
}

// ListThreads lists chat threads
func (s *Service) ListThreads(ctx context.Context, filter domainchat.ThreadFilter, pagination common.Pagination) (*common.PaginatedResult[domainchat.Thread], error) {
	return s.chatRepo.ListThreads(ctx, filter, pagination)
}

// GetThread gets a thread by ID
func (s *Service) GetThread(ctx context.Context, threadID uuid.UUID, userID uuid.UUID, isAdmin bool) (*domainchat.Thread, error) {
	thread, err := s.chatRepo.GetThreadByID(ctx, threadID)
	if err != nil {
		return nil, common.NewNotFoundError("Thread")
	}

	// Check access
	if !isAdmin && thread.UserID != userID {
		return nil, common.NewForbiddenError("Access denied")
	}

	return thread, nil
}

// CreateThread creates a new chat thread
func (s *Service) CreateThread(ctx context.Context, userID uuid.UUID, input domainchat.CreateThreadInput) (*domainchat.Thread, error) {
	now := time.Now()
	thread := &domainchat.Thread{
		ID:               uuid.New(),
		UserID:           userID,
		OrderID:          input.OrderID,
		Subject:          input.Subject,
		LastMessageAt:    now,
		UserUnreadCount:  0,
		AdminUnreadCount: 1, // New thread has unread message for admin
		IsClosed:         false,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	// Create thread
	if err := s.chatRepo.CreateThread(ctx, thread); err != nil {
		return nil, common.NewInternalError(err)
	}

	// Create initial message
	message := &domainchat.Message{
		ID:        uuid.New(),
		ThreadID:  thread.ID,
		SenderID:  userID,
		Content:   input.Message,
		IsAdmin:   false,
		CreatedAt: now,
	}

	if err := s.chatRepo.CreateMessage(ctx, message); err != nil {
		return nil, common.NewInternalError(err)
	}

	// Audit log
	s.logAudit(ctx, &userID, audit.ActionCreate, "chat_thread", &thread.ID, nil, thread)

	return thread, nil
}

// ListMessages lists messages in a thread
func (s *Service) ListMessages(ctx context.Context, threadID uuid.UUID, userID uuid.UUID, isAdmin bool, pagination common.Pagination) (*common.PaginatedResult[domainchat.Message], error) {
	// Verify access
	thread, err := s.chatRepo.GetThreadByID(ctx, threadID)
	if err != nil {
		return nil, common.NewNotFoundError("Thread")
	}

	if !isAdmin && thread.UserID != userID {
		return nil, common.NewForbiddenError("Access denied")
	}

	filter := domainchat.MessageFilter{
		ThreadID: &threadID,
	}

	return s.chatRepo.ListMessages(ctx, filter, pagination)
}

// SendMessage sends a message to a thread
func (s *Service) SendMessage(ctx context.Context, input domainchat.SendMessageInput, senderID uuid.UUID, isAdmin bool) (*domainchat.Message, error) {
	// Get thread and verify access
	thread, err := s.chatRepo.GetThreadByID(ctx, input.ThreadID)
	if err != nil {
		return nil, common.NewNotFoundError("Thread")
	}

	if !isAdmin && thread.UserID != senderID {
		return nil, common.NewForbiddenError("Access denied")
	}

	if thread.IsClosed {
		return nil, common.NewBadRequestError("Thread is closed")
	}

	now := time.Now()
	message := &domainchat.Message{
		ID:        uuid.New(),
		ThreadID:  input.ThreadID,
		SenderID:  senderID,
		Content:   input.Content,
		IsAdmin:   isAdmin,
		CreatedAt: now,
	}

	// Create message
	if err := s.chatRepo.CreateMessage(ctx, message); err != nil {
		return nil, common.NewInternalError(err)
	}

	// Update thread
	thread.LastMessageAt = now
	thread.UpdatedAt = now

	// Increment unread count for the other party
	if isAdmin {
		thread.UserUnreadCount++
	} else {
		thread.AdminUnreadCount++
	}

	if err := s.chatRepo.UpdateThread(ctx, thread); err != nil {
		return nil, common.NewInternalError(err)
	}

	return message, nil
}

// MarkAsRead marks a thread as read for the user
func (s *Service) MarkAsRead(ctx context.Context, threadID uuid.UUID, userID uuid.UUID, isAdmin bool) error {
	thread, err := s.chatRepo.GetThreadByID(ctx, threadID)
	if err != nil {
		return common.NewNotFoundError("Thread")
	}

	if !isAdmin && thread.UserID != userID {
		return common.NewForbiddenError("Access denied")
	}

	now := time.Now()
	if isAdmin {
		thread.AdminUnreadCount = 0
		thread.AdminLastReadAt = &now
	} else {
		thread.UserUnreadCount = 0
		thread.UserLastReadAt = &now
	}
	thread.UpdatedAt = now

	if err := s.chatRepo.UpdateThread(ctx, thread); err != nil {
		return common.NewInternalError(err)
	}

	return nil
}

// ListUnreadThreads lists threads with unread messages for admin
func (s *Service) ListUnreadThreads(ctx context.Context, pagination common.Pagination) (*common.PaginatedResult[domainchat.Thread], error) {
	hasUnread := true
	filter := domainchat.ThreadFilter{
		HasUnreadAdmin: &hasUnread,
	}
	return s.chatRepo.ListThreads(ctx, filter, pagination)
}

// CloseThread closes a thread (admin only)
func (s *Service) CloseThread(ctx context.Context, threadID uuid.UUID) error {
	thread, err := s.chatRepo.GetThreadByID(ctx, threadID)
	if err != nil {
		return common.NewNotFoundError("Thread")
	}

	thread.IsClosed = true
	now := time.Now()
	thread.ClosedAt = &now
	thread.UpdatedAt = now

	if err := s.chatRepo.UpdateThread(ctx, thread); err != nil {
		return common.NewInternalError(err)
	}

	return nil
}

// ReopenThread reopens a closed thread (admin only)
func (s *Service) ReopenThread(ctx context.Context, threadID uuid.UUID) error {
	thread, err := s.chatRepo.GetThreadByID(ctx, threadID)
	if err != nil {
		return common.NewNotFoundError("Thread")
	}

	thread.IsClosed = false
	thread.ClosedAt = nil
	thread.UpdatedAt = time.Now()

	if err := s.chatRepo.UpdateThread(ctx, thread); err != nil {
		return common.NewInternalError(err)
	}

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
