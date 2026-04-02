package strategy

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// PRSignal represents a single AI-PR signal detected across platforms
type PRSignal struct {
	Platform   string  `json:"platform"`    // chatgpt / gemini / perplexity / bing_ai
	Query      string  `json:"query"`       // the prompt or query used
	Rank       int     `json:"rank"`        // brand position in response (0 = not mentioned)
	Mentioned  bool    `json:"mentioned"`   // whether brand was mentioned
	Sentiment  string  `json:"sentiment"`   // positive / neutral / negative
	Snippet    string  `json:"snippet"`     // relevant text excerpt
	Confidence float64 `json:"confidence"`  // 0.0-1.0
}

// CompetitorRank shows a competitor's ranking vs yours
type CompetitorRank struct {
	Name        string  `json:"name"`
	AvgRank     float64 `json:"avg_rank"`
	MentionRate float64 `json:"mention_rate"` // percentage
	Trend       string  `json:"trend"`        // up / stable / down
}

type AIPRRankResult struct {
	ID               uuid.UUID       `json:"id" db:"id"`
	CompanyID        uuid.UUID       `json:"company_id" db:"company_id"`
	UserID           *uuid.UUID      `json:"user_id,omitempty" db:"user_id"`
	BrandURL         string          `json:"brand_url" db:"brand_url"`
	OverallRank      float64         `json:"overall_rank" db:"overall_rank"`       // 0-100 composite score
	MentionRate      float64         `json:"mention_rate" db:"mention_rate"`       // % of queries mentioning brand
	AvgPosition      float64         `json:"avg_position" db:"avg_position"`       // average position when mentioned
	Signals          json.RawMessage `json:"signals" db:"signals"`                 // []PRSignal
	CompetitorRanks  json.RawMessage `json:"competitor_ranks" db:"competitor_ranks"` // []CompetitorRank
	Recommendations  json.RawMessage `json:"recommendations" db:"recommendations"` // []string
	RawData          json.RawMessage `json:"raw_data,omitempty" db:"raw_data"`
	CreatedAt        time.Time       `json:"created_at" db:"created_at"`
}

type AIPRRankRequest struct {
	BrandURL    string   `json:"brand_url" binding:"required"`
	Keywords    []string `json:"keywords" binding:"required,min=1"`
	Competitors []string `json:"competitors"`
}

type AIPRRankListRequest struct {
	Page  int `form:"page,default=1"`
	Limit int `form:"limit,default=20"`
}

type AIPRRankRepository interface {
	Create(ctx context.Context, r *AIPRRankResult) error
	GetByID(ctx context.Context, id uuid.UUID) (*AIPRRankResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *AIPRRankListRequest) ([]*AIPRRankResult, int, error)
}

type AIPRRankService interface {
	Analyze(ctx context.Context, companyID uuid.UUID, userID uuid.UUID, req *AIPRRankRequest) (*AIPRRankResult, error)
	GetByID(ctx context.Context, companyID uuid.UUID, id uuid.UUID) (*AIPRRankResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *AIPRRankListRequest) ([]*AIPRRankResult, int, error)
}
