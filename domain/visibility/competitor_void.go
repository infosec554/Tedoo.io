package visibility

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// MarketGap represents a gap where competitors are weak
type MarketGap struct {
	Topic       string   `json:"topic"`
	Description string   `json:"description"`
	Score       int      `json:"score"` // opportunity score 0-100
	Competitors []string `json:"competitors"` // who is weak here
}

// CompetitorProfile holds analysis of one competitor
type CompetitorProfile struct {
	Name           string   `json:"name"`
	URL            string   `json:"url"`
	OverallScore   int      `json:"overall_score"`
	StrongTopics   []string `json:"strong_topics"`
	WeakTopics     []string `json:"weak_topics"`
	AIVisibility   int      `json:"ai_visibility"` // 0-100 how visible in AI
}

// OpportunityItem represents something the brand can capture
type OpportunityItem struct {
	Topic       string `json:"topic"`
	Score       int    `json:"score"` // opportunity score 0-100
	Description string `json:"description"`
	Difficulty  string `json:"difficulty"` // easy / medium / hard
}

type CompetitorVoidResult struct {
	ID            uuid.UUID       `json:"id" db:"id"`
	CompanyID     uuid.UUID       `json:"company_id" db:"company_id"`
	UserID        *uuid.UUID      `json:"user_id,omitempty" db:"user_id"`
	BrandURL      string          `json:"brand_url" db:"brand_url"`
	OverallScore  int             `json:"overall_score" db:"overall_score"`
	Competitors   json.RawMessage `json:"competitors" db:"competitors"`     // []CompetitorProfile
	MarketGaps    json.RawMessage `json:"market_gaps" db:"market_gaps"`     // []MarketGap
	Opportunities json.RawMessage `json:"opportunities" db:"opportunities"` // []OpportunityItem
	RawData       json.RawMessage `json:"raw_data,omitempty" db:"raw_data"`
	CreatedAt     time.Time       `json:"created_at" db:"created_at"`
}

type CompetitorVoidRequest struct {
	BrandURL    string   `json:"brand_url" binding:"required" example:"acme.com"`
	Competitors []string `json:"competitors" example:"[\"competitor1.com\",\"competitor2.com\"]"`
}

type CompetitorVoidListRequest struct {
	BrandURL string `form:"brand_url"`
	Page     int    `form:"page,default=1"`
	Limit    int    `form:"limit,default=20"`
}

type CompetitorVoidRepository interface {
	Create(ctx context.Context, result *CompetitorVoidResult) error
	GetByID(ctx context.Context, id uuid.UUID) (*CompetitorVoidResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *CompetitorVoidListRequest) ([]*CompetitorVoidResult, int, error)
	GetLatest(ctx context.Context, companyID uuid.UUID, brandURL string) (*CompetitorVoidResult, error)
}

type CompetitorVoidService interface {
	Analyze(ctx context.Context, companyID uuid.UUID, userID uuid.UUID, req *CompetitorVoidRequest) (*CompetitorVoidResult, error)
	GetByID(ctx context.Context, companyID uuid.UUID, id uuid.UUID) (*CompetitorVoidResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *CompetitorVoidListRequest) ([]*CompetitorVoidResult, int, error)
}
