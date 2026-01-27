package order

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"github.com/sawaa/backend/internal/adapters/storage"
	"github.com/sawaa/backend/internal/domain/audit"
	"github.com/sawaa/backend/internal/domain/common"
	"github.com/sawaa/backend/internal/domain/order"
	"github.com/sawaa/backend/internal/domain/service"
	"github.com/sawaa/backend/internal/domain/tracking"
)

const (
	PaymentWindowHours = 48
	MaxDocsPerCategory = 5
)

// Service handles order business logic
type Service struct {
	orderRepo    order.Repository
	serviceRepo  service.Repository
	s3Client     *storage.S3Client
	auditRepo    audit.Repository
	stateMachine *order.StateMachine
}

// NewService creates a new order service
func NewService(
	orderRepo order.Repository,
	serviceRepo service.Repository,
	s3Client *storage.S3Client,
	auditRepo audit.Repository,
) *Service {
	return &Service{
		orderRepo:    orderRepo,
		serviceRepo:  serviceRepo,
		s3Client:     s3Client,
		auditRepo:    auditRepo,
		stateMachine: order.NewStateMachine(),
	}
}

// Create creates a new order in DRAFT status
func (s *Service) Create(ctx context.Context, userID uuid.UUID, input order.CreateOrderInput) (*order.Order, error) {
	// Get service to get price
	svc, err := s.serviceRepo.GetByID(ctx, input.ServiceID)
	if err != nil {
		return nil, common.NewNotFoundError("Service")
	}
	if !svc.Active {
		return nil, common.NewBadRequestError("Service is not available")
	}

	// Create order
	newOrder := &order.Order{
		ID:                  uuid.New(),
		UserID:              userID,
		ServiceID:           input.ServiceID,
		Status:              order.StatusDraft,
		TotalAmountPiastres: svc.PricePiastres,
		Notes:               input.Notes,
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}

	// Create order
	if err := s.orderRepo.Create(ctx, newOrder); err != nil {
		return nil, common.NewInternalError(err)
	}

	// Create travelers
	for i, travelerInput := range input.Travelers {
		passportExpiry, _ := time.Parse("2006-01-02", travelerInput.PassportExpiry)
		dob, _ := time.Parse("2006-01-02", travelerInput.DateOfBirth)

		traveler := &order.Traveler{
			ID:             uuid.New(),
			OrderID:        newOrder.ID,
			FullName:       travelerInput.FullName,
			Nationality:    travelerInput.Nationality,
			PassportNo:     travelerInput.PassportNo,
			PassportExpiry: passportExpiry,
			DateOfBirth:    dob,
			Gender:         travelerInput.Gender,
			Notes:          travelerInput.Notes,
			SortOrder:      i,
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		}

		if err := s.orderRepo.CreateTraveler(ctx, traveler); err != nil {
			return nil, common.NewInternalError(err)
		}
	}

	// Audit log
	s.logAudit(ctx, &userID, audit.ActionCreate, audit.EntityOrder, &newOrder.ID, nil, newOrder)

	// Return with travelers
	return s.orderRepo.GetByIDWithDetails(ctx, newOrder.ID)
}

// Submit submits an order (DRAFT -> SUBMITTED -> PAYMENT_REQUIRED)
func (s *Service) Submit(ctx context.Context, orderID uuid.UUID, userID uuid.UUID) (*order.Order, error) {
	ord, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return nil, common.NewNotFoundError("Order")
	}

	// Check ownership
	if ord.UserID != userID {
		return nil, common.NewForbiddenError("Access denied")
	}

	// Transition to SUBMITTED
	if err := s.stateMachine.TransitionToSubmitted(ord); err != nil {
		return nil, err
	}

	// Immediately transition to PAYMENT_REQUIRED
	if err := s.stateMachine.TransitionToPaymentRequired(ord); err != nil {
		return nil, err
	}

	// Set payment deadline (48 hours)
	now := time.Now()
	deadline := now.Add(PaymentWindowHours * time.Hour)
	ord.PaymentDeadline = &deadline
	ord.SubmittedAt = &now
	ord.UpdatedAt = now

	if err := s.orderRepo.Update(ctx, ord); err != nil {
		return nil, common.NewInternalError(err)
	}

	// Audit log
	s.logAudit(ctx, &userID, audit.ActionStatusChange, audit.EntityOrder, &ord.ID, order.StatusDraft, ord.Status)

	return ord, nil
}

// GetByID gets an order by ID
func (s *Service) GetByID(ctx context.Context, orderID uuid.UUID) (*order.Order, error) {
	return s.orderRepo.GetByIDWithDetails(ctx, orderID)
}

// List lists orders with filtering and pagination
func (s *Service) List(ctx context.Context, filter order.OrderFilter, pagination common.Pagination) (*common.PaginatedResult[order.Order], error) {
	return s.orderRepo.List(ctx, filter, pagination)
}

// UpdateStatus updates order status (admin only)
func (s *Service) UpdateStatus(ctx context.Context, orderID uuid.UUID, status order.Status, notes string, adminID uuid.UUID) (*order.Order, error) {
	ord, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return nil, common.NewNotFoundError("Order")
	}

	oldStatus := ord.Status

	// Use state machine to transition
	if err := s.stateMachine.TransitionToNextProcessingStatus(ord, status); err != nil {
		return nil, err
	}

	if notes != "" {
		ord.AdminNotes = notes
	}
	ord.UpdatedAt = time.Now()

	// Check for completion
	if status == order.StatusDelivered {
		now := time.Now()
		ord.CompletedAt = &now
	}

	if err := s.orderRepo.Update(ctx, ord); err != nil {
		return nil, common.NewInternalError(err)
	}

	// Audit log
	s.logAudit(ctx, &adminID, audit.ActionStatusChange, audit.EntityOrder, &ord.ID, oldStatus, status)

	return ord, nil
}

// UpdateAdminNotes updates admin notes
func (s *Service) UpdateAdminNotes(ctx context.Context, orderID uuid.UUID, notes string, adminID uuid.UUID) (*order.Order, error) {
	ord, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return nil, common.NewNotFoundError("Order")
	}

	oldNotes := ord.AdminNotes
	ord.AdminNotes = notes
	ord.UpdatedAt = time.Now()

	if err := s.orderRepo.Update(ctx, ord); err != nil {
		return nil, common.NewInternalError(err)
	}

	s.logAudit(ctx, &adminID, audit.ActionUpdate, audit.EntityOrder, &ord.ID, oldNotes, notes)

	return ord, nil
}

// UploadResult contains presigned URL and document info
type UploadResult struct {
	UploadURL  string    `json:"upload_url"`
	DocumentID uuid.UUID `json:"document_id"`
}

// GenerateDocumentUploadURL generates a presigned URL for document upload
func (s *Service) GenerateDocumentUploadURL(
	ctx context.Context,
	orderID uuid.UUID,
	userID uuid.UUID,
	travelerID *uuid.UUID,
	category order.DocumentCategory,
	fileName string,
	contentType string,
	fileSize int,
) (*UploadResult, error) {
	// Verify order ownership
	ord, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return nil, common.NewNotFoundError("Order")
	}
	if ord.UserID != userID {
		return nil, common.NewForbiddenError("Access denied")
	}

	// Validate content type
	allowedTypes := map[string]bool{
		"image/jpeg":      true,
		"image/jpg":       true,
		"image/png":       true,
		"application/pdf": true,
	}
	if !allowedTypes[contentType] {
		return nil, common.NewBadRequestError("Invalid file type. Allowed: jpg, jpeg, png, pdf")
	}

	// Validate file size (max 10MB)
	if fileSize > 10*1024*1024 {
		return nil, common.NewBadRequestError("File size exceeds 10MB limit")
	}

	// Check document count for category
	count, err := s.orderRepo.CountDocumentsByCategory(ctx, orderID, category)
	if err != nil {
		return nil, common.NewInternalError(err)
	}
	if count >= MaxDocsPerCategory {
		return nil, common.NewBadRequestError("Maximum documents per category reached")
	}

	// Generate S3 key
	docID := uuid.New()
	key := s.s3Client.GenerateDocumentKey(orderID, fileName)

	// Generate presigned URL
	uploadURL, err := s.s3Client.GeneratePresignedPutURL(ctx, s.s3Client.GetDocumentBucket(), key, contentType)
	if err != nil {
		return nil, common.NewInternalError(err)
	}

	// Create document record (pending upload confirmation)
	doc := &order.Document{
		ID:          docID,
		OrderID:     orderID,
		TravelerID:  travelerID,
		Category:    category,
		FileKey:     key,
		FileName:    fileName,
		FileSize:    fileSize,
		ContentType: contentType,
		FileHash:    "", // Will be set after upload confirmation
		CreatedAt:   time.Now(),
	}

	if err := s.orderRepo.CreateDocument(ctx, doc); err != nil {
		return nil, common.NewInternalError(err)
	}

	return &UploadResult{
		UploadURL:  uploadURL,
		DocumentID: docID,
	}, nil
}

// GetDocuments gets all documents for an order with download URLs
func (s *Service) GetDocuments(ctx context.Context, orderID uuid.UUID) ([]order.Document, error) {
	docs, err := s.orderRepo.GetDocumentsByOrderID(ctx, orderID)
	if err != nil {
		return nil, common.NewInternalError(err)
	}

	// Add download URLs
	for i := range docs {
		url, err := s.s3Client.GeneratePresignedGetURL(ctx, s.s3Client.GetDocumentBucket(), docs[i].FileKey)
		if err != nil {
			log.Warn().Err(err).Str("key", docs[i].FileKey).Msg("Failed to generate download URL")
			continue
		}
		docs[i].DownloadURL = url
	}

	return docs, nil
}

// GetTimeline gets order tracking timeline
func (s *Service) GetTimeline(ctx context.Context, orderID uuid.UUID) (*tracking.OrderTimeline, error) {
	// This would be implemented by the tracking service
	// For now, return a placeholder
	return &tracking.OrderTimeline{
		OrderID: orderID,
		Steps:   []tracking.OrderStepStatus{},
	}, nil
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
