package service

import (
	"time"

	"github.com/google/uuid"
)

// Service represents a visa/umrah package
type Service struct {
	ID            uuid.UUID  `json:"id"`
	Title         string     `json:"title"`
	Country       string     `json:"country,omitempty"`
	VisaType      string     `json:"visa_type,omitempty"`
	PricePiastres int64      `json:"price_piastres"`
	Description   string     `json:"description,omitempty"`
	Requirements  []string   `json:"requirements,omitempty"`
	Active        bool       `json:"active"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	DeletedAt     *time.Time `json:"-"`

	// Gallery images (populated on fetch)
	Images []ServiceImage `json:"images,omitempty"`
}

// PriceSDG returns the price in SDG (for display)
func (s *Service) PriceSDG() float64 {
	return float64(s.PricePiastres) / 100.0
}

// SDGToPiastres converts SDG to piastres
func SDGToPiastres(sdg float64) int64 {
	return int64(sdg * 100)
}

// ServiceImage represents a gallery image
type ServiceImage struct {
	ID          uuid.UUID `json:"id"`
	ServiceID   uuid.UUID `json:"service_id"`
	FileKey     string    `json:"-"` // Never expose S3 key
	FileName    string    `json:"file_name,omitempty"`
	FileSize    int       `json:"file_size,omitempty"`
	ContentType string    `json:"content_type,omitempty"`
	SortOrder   int       `json:"sort_order"`
	CreatedAt   time.Time `json:"created_at"`

	// Presigned URL (populated on request)
	URL string `json:"url,omitempty"`
}

// CreateServiceInput represents input for creating a new service
type CreateServiceInput struct {
	Title        string   `json:"title" validate:"required,min=2,max=255"`
	Country      string   `json:"country" validate:"omitempty,max=100"`
	VisaType     string   `json:"visa_type" validate:"omitempty,max=100"`
	PriceSDG     float64  `json:"price_sdg" validate:"required,gt=0"` // Accept float, convert to piastres
	Description  string   `json:"description" validate:"omitempty,max=5000"`
	Requirements []string `json:"requirements" validate:"omitempty,max=20,dive,max=500"`
	Active       *bool    `json:"active"`
}

// ToPiastres converts SDG to piastres
func (c *CreateServiceInput) ToPiastres() int64 {
	return int64(c.PriceSDG * 100)
}

// UpdateServiceInput represents input for updating a service
type UpdateServiceInput struct {
	Title        *string   `json:"title" validate:"omitempty,min=2,max=255"`
	Country      *string   `json:"country" validate:"omitempty,max=100"`
	VisaType     *string   `json:"visa_type" validate:"omitempty,max=100"`
	PriceSDG     *float64  `json:"price_sdg" validate:"omitempty,gt=0"`
	Description  *string   `json:"description" validate:"omitempty,max=5000"`
	Requirements *[]string `json:"requirements" validate:"omitempty,max=20,dive,max=500"`
	Active       *bool     `json:"active"`
}

// ServiceFilter for listing services
type ServiceFilter struct {
	Active   *bool
	Country  *string
	VisaType *string
	Search   *string // Search in title, description
	MinPrice *int64  // In piastres
	MaxPrice *int64  // In piastres
}
