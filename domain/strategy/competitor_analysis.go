package strategy

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// CompetitorDetail describes a single competitor's AI presence
type CompetitorDetail struct {
	Name            string  `json:"name"`
	BrandURL        string  `json:"brand_url"`
	VisibilityScore float64 `json:"visibility_score"` // 0-100
	MentionRate     float64 `json:"mention_rate"`     // percentage
	Sentiment       string  `json:"sentiment"`        // positive / neutral / negative
	Strengths       []string `json:"strengths"`
	Weaknesses      []string `json:"weaknesses"`
}

// GapOpportunity represents a strategic gap to exploit
type GapOpportunity struct {
	Category    string  `json:"category"`    // content / technical / authority / coverage
	Description string  `json:"description"`
	Difficulty  string  `json:"difficulty"`  // easy / medium / hard
	Impact      string  `json:"impact"`      // low / medium / high
	Priority    int     `json:"priority"`    // 1-10
}

type CompetitorAnalysisResult struct {
	ID              uuid.UUID       `json:"id" db:"id"`
	CompanyID       uuid.UUID       `json:"company_id" db:"company_id"`
	UserID          *uuid.UUID      `json:"user_id,omitempty" db:"user_id"`
	BrandURL        string          `json:"brand_url" db:"brand_url"`
	MarketPosition  int             `json:"market_position" db:"market_position"`   // 1-N ranking
	ThreatLevel     string          `json:"threat_level" db:"threat_level"`         // low / medium / high / critical
	Competitors     json.RawMessage `json:"competitors" db:"competitors"`           // []CompetitorDetail
	Gaps            json.RawMessage `json:"gaps" db:"gaps"`                         // []GapOpportunity
	Recommendations json.RawMessage `json:"recommendations" db:"recommendations"`
	RawData         json.RawMessage `json:"raw_data,omitempty" db:"raw_data"`
	CreatedAt       time.Time       `json:"created_at" db:"created_at"`
}

type CompetitorAnalysisRequest struct {
	BrandURL    string   `json:"brand_url" binding:"required"`
	Competitors []string `json:"competitors" binding:"required,min=1"`
}

type CompetitorAnalysisListRequest struct {
	Page  int `form:"page,default=1"`
	Limit int `form:"limit,default=20"`
}

type CompetitorAnalysisRepository interface {
	Create(ctx context.Context, r *CompetitorAnalysisResult) error
	GetByID(ctx context.Context, id uuid.UUID) (*CompetitorAnalysisResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *CompetitorAnalysisListRequest) ([]*CompetitorAnalysisResult, int, error)
}

type CompetitorAnalysisService interface {
	Analyze(ctx context.Context, companyID uuid.UUID, userID uuid.UUID, req *CompetitorAnalysisRequest) (*CompetitorAnalysisResult, error)
	GetByID(ctx context.Context, companyID uuid.UUID, id uuid.UUID) (*CompetitorAnalysisResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *CompetitorAnalysisListRequest) ([]*CompetitorAnalysisResult, int, error)
}
