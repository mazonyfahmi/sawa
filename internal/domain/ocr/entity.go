package ocr

import "time"

// PassportData represents extracted passport details
type PassportData struct {
	FullName    string     `json:"full_name"`
	PassportNo  string     `json:"passport_no"`
	Nationality string     `json:"nationality"`
	DateOfBirth *time.Time `json:"date_of_birth"`
	ExpiryDate  *time.Time `json:"expiry_date"`
	Sex         string     `json:"sex"`
}

// ExtractionResult represents the result of an OCR operation
type ExtractionResult struct {
	Data    *PassportData `json:"data"`
	RawText string        `json:"raw_text,omitempty"` // Debugging
	Error   string        `json:"error,omitempty"`
}
