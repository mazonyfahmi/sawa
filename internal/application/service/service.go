package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"github.com/sawaa/backend/internal/adapters/storage"
	"github.com/sawaa/backend/internal/domain/audit"
	"github.com/sawaa/backend/internal/domain/common"
	domainservice "github.com/sawaa/backend/internal/domain/service"
)

// Service handles service business logic
type Service struct {
	serviceRepo domainservice.Repository
	s3Client    *storage.S3Client
	auditRepo   audit.Repository
}

// NewService creates a new service service
func NewService(
	serviceRepo domainservice.Repository,
	s3Client *storage.S3Client,
	auditRepo audit.Repository,
) *Service {
	return &Service{
		serviceRepo: serviceRepo,
		s3Client:    s3Client,
		auditRepo:   auditRepo,
	}
}

// List lists services with filtering and pagination
func (s *Service) List(ctx context.Context, filter domainservice.ServiceFilter, pagination common.Pagination) (*common.PaginatedResult[domainservice.Service], error) {
	return s.serviceRepo.List(ctx, filter, pagination)
}

// GetByID gets a service by ID
func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*domainservice.Service, error) {
	svc, err := s.serviceRepo.GetByID(ctx, id)
	if err != nil {
		return nil, common.NewNotFoundError("Service")
	}

	// Add image URLs
	for i := range svc.Images {
		if svc.Images[i].FileKey != "" {
			url, err := s.s3Client.GeneratePresignedGetURL(ctx, s.s3Client.GetServicesBucket(), svc.Images[i].FileKey)
			if err == nil {
				svc.Images[i].URL = url
			}
		}
	}

	return svc, nil
}

// Create creates a new service
func (s *Service) Create(ctx context.Context, input domainservice.CreateServiceInput, adminID uuid.UUID) (*domainservice.Service, error) {
	active := true
	if input.Active != nil {
		active = *input.Active
	}

	svc := &domainservice.Service{
		ID:            uuid.New(),
		Title:         input.Title,
		Country:       input.Country,
		VisaType:      input.VisaType,
		PricePiastres: domainservice.SDGToPiastres(input.PriceSDG),
		Description:   input.Description,
		Requirements:  input.Requirements,
		Active:        active,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := s.serviceRepo.Create(ctx, svc); err != nil {
		return nil, common.NewInternalError(err)
	}

	// Audit log
	s.logAudit(ctx, &adminID, audit.ActionCreate, audit.EntityService, &svc.ID, nil, svc)

	return svc, nil
}

// Update updates a service
func (s *Service) Update(ctx context.Context, id uuid.UUID, input domainservice.UpdateServiceInput, adminID uuid.UUID) (*domainservice.Service, error) {
	svc, err := s.serviceRepo.GetByID(ctx, id)
	if err != nil {
		return nil, common.NewNotFoundError("Service")
	}

	oldSvc := *svc

	// Apply updates
	if input.Title != nil {
		svc.Title = *input.Title
	}
	if input.Country != nil {
		svc.Country = *input.Country
	}
	if input.VisaType != nil {
		svc.VisaType = *input.VisaType
	}
	if input.PriceSDG != nil {
		svc.PricePiastres = domainservice.SDGToPiastres(*input.PriceSDG)
	}
	if input.Description != nil {
		svc.Description = *input.Description
	}
	if input.Requirements != nil {
		svc.Requirements = *input.Requirements
	}
	if input.Active != nil {
		svc.Active = *input.Active
	}
	svc.UpdatedAt = time.Now()

	if err := s.serviceRepo.Update(ctx, svc); err != nil {
		return nil, common.NewInternalError(err)
	}

	// Audit log
	s.logAudit(ctx, &adminID, audit.ActionUpdate, audit.EntityService, &svc.ID, oldSvc, svc)

	return svc, nil
}

// Delete soft-deletes a service
func (s *Service) Delete(ctx context.Context, id uuid.UUID, adminID uuid.UUID) error {
	svc, err := s.serviceRepo.GetByID(ctx, id)
	if err != nil {
		return common.NewNotFoundError("Service")
	}

	svc.Active = false
	svc.UpdatedAt = time.Now()
	now := time.Now()
	svc.DeletedAt = &now

	if err := s.serviceRepo.Update(ctx, svc); err != nil {
		return common.NewInternalError(err)
	}

	// Audit log
	s.logAudit(ctx, &adminID, audit.ActionDelete, audit.EntityService, &id, nil, nil)

	return nil
}

// ImageUploadResult contains presigned URL and image info
type ImageUploadResult struct {
	UploadURL string    `json:"upload_url"`
	ImageID   uuid.UUID `json:"image_id"`
}

// GenerateImageUploadURL generates a presigned URL for image upload
func (s *Service) GenerateImageUploadURL(ctx context.Context, serviceID uuid.UUID, fileName, contentType string, fileSize int, adminID uuid.UUID) (*ImageUploadResult, error) {
	// Verify service exists
	_, err := s.serviceRepo.GetByID(ctx, serviceID)
	if err != nil {
		return nil, common.NewNotFoundError("Service")
	}

	// Validate content type
	allowedTypes := map[string]bool{
		"image/jpeg": true,
		"image/jpg":  true,
		"image/png":  true,
		"image/webp": true,
	}
	if !allowedTypes[contentType] {
		return nil, common.NewBadRequestError("Invalid file type. Allowed: jpg, jpeg, png, webp")
	}

	// Validate file size (max 5MB)
	if fileSize > 5*1024*1024 {
		return nil, common.NewBadRequestError("File size exceeds 5MB limit")
	}

	// Generate S3 key
	imageID := uuid.New()
	key := s.s3Client.GenerateServiceImageKey(serviceID, fileName)

	// Generate presigned URL
	uploadURL, err := s.s3Client.GeneratePresignedPutURL(ctx, s.s3Client.GetServicesBucket(), key, contentType)
	if err != nil {
		return nil, common.NewInternalError(err)
	}

	// Get current image count for sort order
	images, _ := s.serviceRepo.GetImages(ctx, serviceID)
	sortOrder := len(images)

	// Create image record
	image := &domainservice.ServiceImage{
		ID:          imageID,
		ServiceID:   serviceID,
		FileKey:     key,
		FileName:    fileName,
		FileSize:    fileSize,
		ContentType: contentType,
		SortOrder:   sortOrder,
		CreatedAt:   time.Now(),
	}

	if err := s.serviceRepo.AddImage(ctx, image); err != nil {
		return nil, common.NewInternalError(err)
	}

	// Audit log
	s.logAudit(ctx, &adminID, audit.ActionUpload, audit.EntityService, &serviceID, nil, fileName)

	return &ImageUploadResult{
		UploadURL: uploadURL,
		ImageID:   imageID,
	}, nil
}

// DeleteImage deletes a service image
func (s *Service) DeleteImage(ctx context.Context, serviceID, imageID uuid.UUID, adminID uuid.UUID) error {
	// Verify service exists
	_, err := s.serviceRepo.GetByID(ctx, serviceID)
	if err != nil {
		return common.NewNotFoundError("Service")
	}

	// Get image
	images, err := s.serviceRepo.GetImages(ctx, serviceID)
	if err != nil {
		return common.NewInternalError(err)
	}

	var targetImage *domainservice.ServiceImage
	for _, img := range images {
		if img.ID == imageID {
			targetImage = &img
			break
		}
	}

	if targetImage == nil {
		return common.NewNotFoundError("Image")
	}

	// Delete from S3
	if err := s.s3Client.DeleteObject(ctx, s.s3Client.GetServicesBucket(), targetImage.FileKey); err != nil {
		log.Warn().Err(err).Str("key", targetImage.FileKey).Msg("Failed to delete image from S3")
	}

	// Delete from database
	if err := s.serviceRepo.DeleteImage(ctx, imageID); err != nil {
		return common.NewInternalError(err)
	}

	// Audit log
	s.logAudit(ctx, &adminID, audit.ActionDelete, audit.EntityService, &serviceID, targetImage.FileName, nil)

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
