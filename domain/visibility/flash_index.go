package visibility

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// PlatformCitationData holds per-AI-platform citation breakdown
type PlatformCitationData struct {
	Platform          string  `json:"platform"`           // chatgpt, gemini, perplexity, claude
	Score             int     `json:"score"`              // 0-100
	CitationSpeed     float64 `json:"citation_speed"`     // avg seconds to first mention
	CitationFrequency float64 `json:"citation_frequency"` // mentions per 100 queries
	SampleQueries     []string `json:"sample_queries"`
}

type FlashIndexResult struct {
	ID                uuid.UUID       `json:"id" db:"id"`
	CompanyID         uuid.UUID       `json:"company_id" db:"company_id"`
	UserID            *uuid.UUID      `json:"user_id,omitempty" db:"user_id"`
	BrandURL          string          `json:"brand_url" db:"brand_url"`
	OverallScore      int             `json:"overall_score" db:"overall_score"`
	CitationSpeed     float64         `json:"citation_speed" db:"citation_speed"`
	CitationFrequency float64         `json:"citation_frequency" db:"citation_frequency"`
	PlatformsData     json.RawMessage `json:"platforms_data" db:"platforms_data"`
	TopKeywords       json.RawMessage `json:"top_keywords" db:"top_keywords"`
	BlindSpots        json.RawMessage `json:"blind_spots" db:"blind_spots"`
	RawData           json.RawMessage `json:"raw_data,omitempty" db:"raw_data"`
	CreatedAt         time.Time       `json:"created_at" db:"created_at"`
}

type FlashIndexRequest struct {
	BrandURL  string   `json:"brand_url" binding:"required" example:"acme.com"`
	Platforms []string `json:"platforms" example:"[\"chatgpt\",\"gemini\",\"perplexity\",\"claude\"]"`
}

type FlashIndexListRequest struct {
	BrandURL string `form:"brand_url"`
	Page     int    `form:"page,default=1"`
	Limit    int    `form:"limit,default=20"`
}

type FlashIndexRepository interface {
	Create(ctx context.Context, result *FlashIndexResult) error
	GetByID(ctx context.Context, id uuid.UUID) (*FlashIndexResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *FlashIndexListRequest) ([]*FlashIndexResult, int, error)
	GetLatest(ctx context.Context, companyID uuid.UUID, brandURL string) (*FlashIndexResult, error)
}

type FlashIndexService interface {
	Analyze(ctx context.Context, companyID uuid.UUID, userID uuid.UUID, req *FlashIndexRequest) (*FlashIndexResult, error)
	GetByID(ctx context.Context, companyID uuid.UUID, id uuid.UUID) (*FlashIndexResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *FlashIndexListRequest) ([]*FlashIndexResult, int, error)
}
