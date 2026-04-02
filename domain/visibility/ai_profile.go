package visibility

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// AIDescription holds how a single AI model describes the brand
type AIDescription struct {
	Platform    string   `json:"platform"`     // chatgpt, gemini, perplexity, claude
	Description string   `json:"description"`  // AI-generated brand description
	Tone        string   `json:"tone"`         // positive / neutral / negative / mixed
	Accuracy    int      `json:"accuracy"`     // 0-100 how accurate vs real info
	KeyFacts    []string `json:"key_facts"`    // facts AI mentions about brand
	Errors      []string `json:"errors"`       // factual errors AI makes
}

// BrandAssociations holds positive and negative brand associations in AI systems
type BrandAssociations struct {
	Positive []string `json:"positive"`
	Negative []string `json:"negative"`
	Neutral  []string `json:"neutral"`
}

// BiasDetail describes a specific bias found
type BiasDetail struct {
	BiasType    string `json:"bias_type"`    // geographic, cultural, sentiment
	Description string `json:"description"`
	Severity    string `json:"severity"` // low / medium / high
}

type AIProfileResult struct {
	ID             uuid.UUID       `json:"id" db:"id"`
	CompanyID      uuid.UUID       `json:"company_id" db:"company_id"`
	UserID         *uuid.UUID      `json:"user_id,omitempty" db:"user_id"`
	BrandURL       string          `json:"brand_url" db:"brand_url"`
	OverallScore   int             `json:"overall_score" db:"overall_score"`
	AccuracyScore  int             `json:"accuracy_score" db:"accuracy_score"`
	Tone           string          `json:"tone" db:"tone"`
	AIDescriptions json.RawMessage `json:"ai_descriptions" db:"ai_descriptions"` // []AIDescription
	Associations   json.RawMessage `json:"associations" db:"associations"`       // BrandAssociations
	PlatformsData  json.RawMessage `json:"platforms_data" db:"platforms_data"`   // per-platform details
	BiasDetected   bool            `json:"bias_detected" db:"bias_detected"`
	BiasDetails    json.RawMessage `json:"bias_details" db:"bias_details"` // []BiasDetail
	RawData        json.RawMessage `json:"raw_data,omitempty" db:"raw_data"`
	CreatedAt      time.Time       `json:"created_at" db:"created_at"`
}

type AIProfileRequest struct {
	BrandURL  string   `json:"brand_url" binding:"required" example:"acme.com"`
	Platforms []string `json:"platforms" example:"[\"chatgpt\",\"gemini\",\"perplexity\",\"claude\"]"`
	Deep      bool     `json:"deep" example:"false"` // deep mode = more queries, slower but richer
}

type AIProfileListRequest struct {
	BrandURL string `form:"brand_url"`
	Page     int    `form:"page,default=1"`
	Limit    int    `form:"limit,default=20"`
}

type AIProfileRepository interface {
	Create(ctx context.Context, result *AIProfileResult) error
	GetByID(ctx context.Context, id uuid.UUID) (*AIProfileResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *AIProfileListRequest) ([]*AIProfileResult, int, error)
	GetLatest(ctx context.Context, companyID uuid.UUID, brandURL string) (*AIProfileResult, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type AIProfileService interface {
	Analyze(ctx context.Context, companyID uuid.UUID, userID uuid.UUID, req *AIProfileRequest) (*AIProfileResult, error)
	GetByID(ctx context.Context, companyID uuid.UUID, id uuid.UUID) (*AIProfileResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *AIProfileListRequest) ([]*AIProfileResult, int, error)
	GetCurrent(ctx context.Context, companyID uuid.UUID, brandURL string) (*AIProfileResult, error)
	Delete(ctx context.Context, companyID uuid.UUID, id uuid.UUID) error
}
