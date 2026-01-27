package ocr

import (
	"context"
	"io"
)

// Provider defines the interface for OCR services
type Provider interface {
	// ExtractPassportData extracts passport details from an image reader
	ExtractPassportData(ctx context.Context, imageReader io.Reader, mimeType string) (*PassportData, error)
}
