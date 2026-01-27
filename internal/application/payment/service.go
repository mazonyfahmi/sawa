package payment

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"github.com/sawaa/backend/internal/adapters/storage"
	"github.com/sawaa/backend/internal/domain/audit"
	"github.com/sawaa/backend/internal/domain/common"
	"github.com/sawaa/backend/internal/domain/order"
	"github.com/sawaa/backend/internal/domain/payment"
	"github.com/sawaa/backend/internal/domain/wallet"
)

// Service handles payment business logic
type Service struct {
	paymentRepo  payment.Repository
	orderRepo    order.Repository
	walletRepo   wallet.Repository
	s3Client     *storage.S3Client
	auditRepo    audit.Repository
	stateMachine *order.StateMachine
}

// NewService creates a new payment service
func NewService(
	paymentRepo payment.Repository,
	orderRepo order.Repository,
	walletRepo wallet.Repository,
	s3Client *storage.S3Client,
	auditRepo audit.Repository,
) *Service {
	return &Service{
		paymentRepo:  paymentRepo,
		orderRepo:    orderRepo,
		walletRepo:   walletRepo,
		s3Client:     s3Client,
		auditRepo:    auditRepo,
		stateMachine: order.NewStateMachine(),
	}
}

// UploadResult contains presigned URL and receipt info
type UploadResult struct {
	UploadURL string    `json:"upload_url"`
	ReceiptID uuid.UUID `json:"receipt_id"`
}

// GenerateReceiptUploadURL generates a presigned URL for receipt upload
func (s *Service) GenerateReceiptUploadURL(ctx context.Context, input payment.UploadReceiptInput, userID uuid.UUID) (*UploadResult, error) {
	// Get order
	ord, err := s.orderRepo.GetByID(ctx, input.OrderID)
	if err != nil {
		return nil, common.NewNotFoundError("Order")
	}

	// Check ownership
	if ord.UserID != userID {
		return nil, common.NewForbiddenError("Access denied")
	}

	// Check if order can accept receipts
	if !ord.Status.CanUploadReceipt() {
		return nil, common.NewBadRequestError("Cannot upload receipt in current order status")
	}

	// Check payment deadline
	if ord.PaymentDeadline != nil && time.Now().After(*ord.PaymentDeadline) {
		return nil, common.NewBadRequestError("Payment window has expired")
	}

	// Check idempotency
	existingReceipt, _ := s.paymentRepo.GetByIdempotencyKey(ctx, input.IdempotencyKey)
	if existingReceipt != nil {
		return nil, common.NewConflictError("Receipt with this idempotency key already exists")
	}

	// Check max receipts
	receiptCount, err := s.paymentRepo.CountByOrderID(ctx, input.OrderID)
	if err != nil {
		return nil, common.NewInternalError(err)
	}
	if receiptCount >= payment.MaxReceiptsPerOrder {
		return nil, common.NewBadRequestError("Maximum receipts per order reached")
	}

	// Validate content type
	allowedTypes := map[string]bool{
		"image/jpeg":      true,
		"image/jpg":       true,
		"image/png":       true,
		"application/pdf": true,
	}
	if !allowedTypes[input.ContentType] {
		return nil, common.NewBadRequestError("Invalid file type")
	}

	// Validate file size
	if input.FileSize > 10*1024*1024 {
		return nil, common.NewBadRequestError("File size exceeds 10MB limit")
	}

	// Generate S3 key
	receiptID := uuid.New()
	key := s.s3Client.GenerateReceiptKey(userID, input.FileName)

	// Generate presigned URL
	uploadURL, err := s.s3Client.GeneratePresignedPutURL(ctx, s.s3Client.GetReceiptBucket(), key, input.ContentType)
	if err != nil {
		return nil, common.NewInternalError(err)
	}

	// Create receipt record
	receipt := &payment.Receipt{
		ID:             receiptID,
		OrderID:        input.OrderID,
		IdempotencyKey: input.IdempotencyKey,
		AmountPiastres: input.ToPiastres(),
		FileKey:        key,
		FileName:       input.FileName,
		FileSize:       input.FileSize,
		ContentType:    input.ContentType,
		Status:         payment.ReceiptStatusPending,
		CreatedAt:      time.Now(),
	}

	if err := s.paymentRepo.Create(ctx, receipt); err != nil {
		return nil, common.NewInternalError(err)
	}

	// Update order status to PAYMENT_UNDER_REVIEW
	if err := s.stateMachine.TransitionToPaymentUnderReview(ord); err == nil {
		ord.UpdatedAt = time.Now()
		if err := s.orderRepo.Update(ctx, ord); err != nil {
			log.Warn().Err(err).Msg("Failed to update order status")
		}
	}

	// Audit log
	s.logAudit(ctx, &userID, audit.ActionUpload, audit.EntityPaymentReceipt, &receiptID, nil, receipt)

	return &UploadResult{
		UploadURL: uploadURL,
		ReceiptID: receiptID,
	}, nil
}

// GetReceipt gets a receipt by ID
func (s *Service) GetReceipt(ctx context.Context, receiptID uuid.UUID, userID uuid.UUID, isAdmin bool) (*payment.Receipt, error) {
	receipt, err := s.paymentRepo.GetByID(ctx, receiptID)
	if err != nil {
		return nil, common.NewNotFoundError("Receipt")
	}

	// Check access
	if !isAdmin {
		ord, err := s.orderRepo.GetByID(ctx, receipt.OrderID)
		if err != nil || ord.UserID != userID {
			return nil, common.NewForbiddenError("Access denied")
		}
	}

	// Add view URL
	if receipt.FileKey != "" {
		url, err := s.s3Client.GeneratePresignedGetURL(ctx, s.s3Client.GetReceiptBucket(), receipt.FileKey)
		if err == nil {
			receipt.ViewURL = url
		}
	}

	return receipt, nil
}

// ListReceiptsByOrder lists receipts for an order
func (s *Service) ListReceiptsByOrder(ctx context.Context, orderID uuid.UUID, userID uuid.UUID, isAdmin bool) ([]payment.Receipt, error) {
	// Check access
	if !isAdmin {
		ord, err := s.orderRepo.GetByID(ctx, orderID)
		if err != nil || ord.UserID != userID {
			return nil, common.NewForbiddenError("Access denied")
		}
	}

	filter := payment.ReceiptFilter{OrderID: &orderID}
	result, err := s.paymentRepo.List(ctx, filter, common.DefaultPagination())
	if err != nil {
		return nil, common.NewInternalError(err)
	}

	// Add view URLs
	for i := range result.Items {
		if result.Items[i].FileKey != "" {
			url, err := s.s3Client.GeneratePresignedGetURL(ctx, s.s3Client.GetReceiptBucket(), result.Items[i].FileKey)
			if err == nil {
				result.Items[i].ViewURL = url
			}
		}
	}

	return result.Items, nil
}

// ListPendingReceipts lists pending receipts for admin review
func (s *Service) ListPendingReceipts(ctx context.Context, pagination common.Pagination) (*common.PaginatedResult[payment.Receipt], error) {
	status := payment.ReceiptStatusPending
	filter := payment.ReceiptFilter{Status: &status}
	return s.paymentRepo.List(ctx, filter, pagination)
}

// ApproveReceipt approves a receipt and credits wallet
func (s *Service) ApproveReceipt(ctx context.Context, input payment.ApproveReceiptInput, adminID uuid.UUID) (*payment.Receipt, error) {
	receipt, err := s.paymentRepo.GetByID(ctx, input.ReceiptID)
	if err != nil {
		return nil, common.NewNotFoundError("Receipt")
	}

	if receipt.Status != payment.ReceiptStatusPending {
		return nil, common.NewBadRequestError("Receipt is not pending")
	}

	// Get order
	ord, err := s.orderRepo.GetByID(ctx, receipt.OrderID)
	if err != nil {
		return nil, common.NewNotFoundError("Order")
	}

	now := time.Now()

	// Update receipt status
	receipt.Status = payment.ReceiptStatusApproved
	receipt.ReviewedBy = &adminID
	receipt.ReviewedAt = &now

	if err := s.paymentRepo.Update(ctx, receipt); err != nil {
		return nil, common.NewInternalError(err)
	}

	// Void other pending receipts for this order
	if err := s.paymentRepo.VoidPendingReceipts(ctx, receipt.OrderID, receipt.ID); err != nil {
		log.Warn().Err(err).Msg("Failed to void pending receipts")
	}

	// Credit wallet
	if err := s.walletRepo.CreditFromReceipt(ctx, ord.UserID, receipt.ID, receipt.AmountPiastres, "Payment receipt approved"); err != nil {
		log.Warn().Err(err).Msg("Failed to credit wallet")
	}

	// Update order
	ord.BankAmountPiastres += receipt.AmountPiastres
	if err := s.stateMachine.TransitionToPaymentConfirmed(ord); err == nil {
		ord.UpdatedAt = now
		if err := s.orderRepo.Update(ctx, ord); err != nil {
			log.Warn().Err(err).Msg("Failed to update order")
		}
	}

	// Audit log
	s.logAudit(ctx, &adminID, audit.ActionApprove, audit.EntityPaymentReceipt, &receipt.ID, payment.ReceiptStatusPending, payment.ReceiptStatusApproved)

	return receipt, nil
}

// RejectReceipt rejects a receipt
func (s *Service) RejectReceipt(ctx context.Context, input payment.RejectReceiptInput, adminID uuid.UUID) (*payment.Receipt, error) {
	receipt, err := s.paymentRepo.GetByID(ctx, input.ReceiptID)
	if err != nil {
		return nil, common.NewNotFoundError("Receipt")
	}

	if receipt.Status != payment.ReceiptStatusPending {
		return nil, common.NewBadRequestError("Receipt is not pending")
	}

	// Get order
	ord, err := s.orderRepo.GetByID(ctx, receipt.OrderID)
	if err != nil {
		return nil, common.NewNotFoundError("Order")
	}

	// Update receipt
	now := time.Now()
	receipt.Status = payment.ReceiptStatusRejected
	receipt.ReviewedBy = &adminID
	receipt.ReviewedAt = &now
	receipt.RejectionReason = input.Reason

	if err := s.paymentRepo.Update(ctx, receipt); err != nil {
		return nil, common.NewInternalError(err)
	}

	// Update order status to PAYMENT_REJECTED
	if err := s.stateMachine.TransitionToPaymentRejected(ord); err == nil {
		ord.UpdatedAt = now
		if err := s.orderRepo.Update(ctx, ord); err != nil {
			log.Warn().Err(err).Msg("Failed to update order status")
		}
	}

	// Audit log
	s.logAudit(ctx, &adminID, audit.ActionReject, audit.EntityPaymentReceipt, &receipt.ID, nil, input.Reason)

	return receipt, nil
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
