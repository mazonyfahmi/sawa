package storage

import (
	"context"
	"fmt"
	"path"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"

	appconfig "github.com/sawaa/backend/internal/infrastructure/config"
)

// S3Client wraps AWS S3 client for object storage operations
type S3Client struct {
	client        *s3.Client
	presignClient *s3.PresignClient
	cfg           appconfig.S3Config
}

// NewS3Client creates a new S3 client
func NewS3Client(cfg appconfig.S3Config) (*S3Client, error) {
	// Create custom resolver for MinIO/custom endpoints
	customResolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...any) (aws.Endpoint, error) {
		if cfg.Endpoint != "" {
			return aws.Endpoint{
				URL:               cfg.Endpoint,
				HostnameImmutable: true,
			}, nil
		}
		return aws.Endpoint{}, &aws.EndpointNotFoundError{}
	})

	awsCfg, err := config.LoadDefaultConfig(context.Background(),
		config.WithRegion(cfg.Region),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			cfg.AccessKeyID, cfg.SecretAccessKey, "",
		)),
		config.WithEndpointResolverWithOptions(customResolver),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.UsePathStyle = cfg.UsePathStyle
	})

	return &S3Client{
		client:        client,
		presignClient: s3.NewPresignClient(client),
		cfg:           cfg,
	}, nil
}

// GeneratePresignedPutURL generates a presigned URL for uploading
func (c *S3Client) GeneratePresignedPutURL(ctx context.Context, bucket, key, contentType string) (string, error) {
	req, err := c.presignClient.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(bucket),
		Key:         aws.String(key),
		ContentType: aws.String(contentType),
	}, s3.WithPresignExpires(c.cfg.PresignExpiry))
	if err != nil {
		return "", fmt.Errorf("failed to generate upload URL: %w", err)
	}
	return req.URL, nil
}

// GeneratePresignedGetURL generates a presigned URL for downloading
func (c *S3Client) GeneratePresignedGetURL(ctx context.Context, bucket, key string) (string, error) {
	req, err := c.presignClient.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(c.cfg.PresignExpiry))
	if err != nil {
		return "", fmt.Errorf("failed to generate download URL: %w", err)
	}
	return req.URL, nil
}

// GenerateReceiptKey generates an S3 key for a receipt
func (c *S3Client) GenerateReceiptKey(userID uuid.UUID, fileName string) string {
	return c.generateKey("receipts", userID, fileName)
}

// GenerateDocumentKey generates an S3 key for a document
func (c *S3Client) GenerateDocumentKey(orderID uuid.UUID, fileName string) string {
	return c.generateKey("documents", orderID, fileName)
}

// GenerateServiceImageKey generates an S3 key for a service image
func (c *S3Client) GenerateServiceImageKey(serviceID uuid.UUID, fileName string) string {
	return c.generateKey("services", serviceID, fileName)
}

// GetReceiptBucket returns the receipts bucket name
func (c *S3Client) GetReceiptBucket() string {
	return c.cfg.BucketReceipts
}

// GetDocumentBucket returns the documents bucket name
func (c *S3Client) GetDocumentBucket() string {
	return c.cfg.BucketDocuments
}

// GetServicesBucket returns the services bucket name
func (c *S3Client) GetServicesBucket() string {
	return c.cfg.BucketServices
}

// DeleteObject deletes an object from S3
func (c *S3Client) DeleteObject(ctx context.Context, bucket, key string) error {
	_, err := c.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("failed to delete object: %w", err)
	}
	return nil
}

// generateKey generates a unique S3 key with date partitioning
func (c *S3Client) generateKey(prefix string, entityID uuid.UUID, fileName string) string {
	now := time.Now()
	ext := path.Ext(fileName)
	return fmt.Sprintf("%s/%d/%02d/%02d/%s/%s%s",
		prefix,
		now.Year(),
		now.Month(),
		now.Day(),
		entityID.String(),
		uuid.New().String(),
		ext,
	)
}

// Config returns the S3 configuration
func (c *S3Client) Config() appconfig.S3Config {
	return c.cfg
}
