package common

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"time"
)

// Pagination represents cursor-based pagination parameters
type Pagination struct {
	Cursor    string `json:"cursor,omitempty"`
	Limit     int    `json:"limit"`
	Direction string `json:"direction,omitempty"` // "next" or "prev"
}

// DefaultPagination returns default pagination settings
func DefaultPagination() Pagination {
	return Pagination{
		Limit:     20,
		Direction: "next",
	}
}

// Validate ensures pagination parameters are valid
func (p *Pagination) Validate() error {
	if p.Limit < 1 {
		p.Limit = 20
	}
	if p.Limit > 100 {
		p.Limit = 100
	}
	if p.Direction != "next" && p.Direction != "prev" {
		p.Direction = "next"
	}
	return nil
}

// CursorData represents decoded cursor information
type CursorData struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
}

// EncodeCursor creates an opaque cursor string
func EncodeCursor(id string, createdAt time.Time) string {
	data := CursorData{ID: id, CreatedAt: createdAt}
	jsonBytes, _ := json.Marshal(data)
	return base64.URLEncoding.EncodeToString(jsonBytes)
}

// DecodeCursor parses an opaque cursor string
func DecodeCursor(cursor string) (*CursorData, error) {
	if cursor == "" {
		return nil, nil
	}
	jsonBytes, err := base64.URLEncoding.DecodeString(cursor)
	if err != nil {
		return nil, errors.New("invalid cursor")
	}
	var data CursorData
	if err := json.Unmarshal(jsonBytes, &data); err != nil {
		return nil, errors.New("invalid cursor format")
	}
	return &data, nil
}

// PaginatedResult represents a paginated response
type PaginatedResult[T any] struct {
	Items      []T     `json:"items"`
	NextCursor *string `json:"next_cursor,omitempty"`
	PrevCursor *string `json:"prev_cursor,omitempty"`
	HasMore    bool    `json:"has_more"`
	Total      *int64  `json:"total,omitempty"` // Optional total count
}

// SortOrder represents sort direction
type SortOrder string

const (
	SortAsc  SortOrder = "ASC"
	SortDesc SortOrder = "DESC"
)

// SortField represents a sortable field
type SortField struct {
	Field string
	Order SortOrder
}
