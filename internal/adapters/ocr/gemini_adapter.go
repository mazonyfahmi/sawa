package ocr

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/google/generative-ai-go/genai"
	"github.com/sawaa/backend/internal/domain/ocr"
	"google.golang.org/api/option"
)

// GeminiAdapter implements ocr.Provider using Google Gemini
type GeminiAdapter struct {
	client *genai.Client
	model  *genai.GenerativeModel
}

// NewGeminiAdapter creates a new Gemini adapter
func NewGeminiAdapter(ctx context.Context, apiKey string) (*GeminiAdapter, error) {
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("failed to create gemini client: %w", err)
	}

	// Use Gemini 1.5 Flash for speed and cost efficiency
	model := client.GenerativeModel("gemini-1.5-flash")
	model.ResponseMIMEType = "application/json" // Force JSON output

	return &GeminiAdapter{
		client: client,
		model:  model,
	}, nil
}

// Close closes the client
func (a *GeminiAdapter) Close() {
	if a.client != nil {
		a.client.Close()
	}
}

// ExtractPassportData extracts data using Gemini
func (a *GeminiAdapter) ExtractPassportData(ctx context.Context, imageReader io.Reader, mimeType string) (*ocr.PassportData, error) {
	// Read image data
	imageData, err := io.ReadAll(imageReader)
	if err != nil {
		return nil, fmt.Errorf("failed to read image data: %w", err)
	}

	// Construct prompt
	prompt := []genai.Part{
		genai.ImageData(mimeType, imageData),
		genai.Text(`
			Extract the following passport details from the image and return them in JSON format.
			If a field is missing or unclear, return null or empty string.
			Dates should be in ISO 8601 format (YYYY-MM-DD).
			
			Target JSON Structure:
			{
				"full_name": "string (Surname + Given Names)",
				"passport_no": "string",
				"nationality": "string (Country Code e.g. SDN)",
				"date_of_birth": "YYYY-MM-DD",
				"expiry_date": "YYYY-MM-DD",
				"sex": "M or F"
			}
		`),
	}

	// Generate content
	resp, err := a.model.GenerateContent(ctx, prompt...)
	if err != nil {
		return nil, fmt.Errorf("failed to generate extracted content: %w", err)
	}

	if len(resp.Candidates) == 0 || resp.Candidates[0].Content == nil {
		return nil, fmt.Errorf("no content generated")
	}

	// Parse JSON
	var result ocr.PassportData
	rawJSON := ""

	for _, part := range resp.Candidates[0].Content.Parts {
		if txt, ok := part.(genai.Text); ok {
			rawJSON += string(txt)
		}
	}

	// Clean markdown code blocks if present (though ResponseMIMEType should handle this)
	rawJSON = strings.TrimPrefix(rawJSON, "```json")
	rawJSON = strings.TrimPrefix(rawJSON, "```")
	rawJSON = strings.TrimSuffix(rawJSON, "```")

	if err := json.Unmarshal([]byte(rawJSON), &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w, raw: %s", err, rawJSON)
	}

	return &result, nil
}
