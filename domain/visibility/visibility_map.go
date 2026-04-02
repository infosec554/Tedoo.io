package visibility

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// TopicVisibility holds visibility details for a single topic
type TopicVisibility struct {
	Topic      string `json:"topic"`
	Score      int    `json:"score"` // 0-100
	Trend      string `json:"trend"` // up / down / stable
	MentionPct float64 `json:"mention_pct"` // 0-100 percent of queries mentioning brand for this topic
}

// BlindZone represents a topic/area where brand is invisible
type BlindZone struct {
	Topic       string `json:"topic"`
	Description string `json:"description"`
	Impact      string `json:"impact"`   // low / medium / high
	Opportunity string `json:"opportunity"` // suggestion for improvement
}

type VisibilityMapResult struct {
	ID            uuid.UUID       `json:"id" db:"id"`
	CompanyID     uuid.UUID       `json:"company_id" db:"company_id"`
	UserID        *uuid.UUID      `json:"user_id,omitempty" db:"user_id"`
	BrandURL      string          `json:"brand_url" db:"brand_url"`
	OverallScore  int             `json:"overall_score" db:"overall_score"`
	TopicsData    json.RawMessage `json:"topics_data" db:"topics_data"`       // []TopicVisibility
	BlindZones    json.RawMessage `json:"blind_zones" db:"blind_zones"`       // []BlindZone
	PlatformsData json.RawMessage `json:"platforms_data" db:"platforms_data"` // per-platform overview
	RawData       json.RawMessage `json:"raw_data,omitempty" db:"raw_data"`
	CreatedAt     time.Time       `json:"created_at" db:"created_at"`
}

type VisibilityMapRequest struct {
	BrandURL  string   `json:"brand_url" binding:"required" example:"acme.com"`
	Platforms []string `json:"platforms" example:"[\"chatgpt\",\"gemini\",\"perplexity\",\"claude\"]"`
}

type VisibilityMapListRequest struct {
	BrandURL string `form:"brand_url"`
	Page     int    `form:"page,default=1"`
	Limit    int    `form:"limit,default=20"`
}

type VisibilityMapRepository interface {
	Create(ctx context.Context, result *VisibilityMapResult) error
	GetByID(ctx context.Context, id uuid.UUID) (*VisibilityMapResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *VisibilityMapListRequest) ([]*VisibilityMapResult, int, error)
	GetLatest(ctx context.Context, companyID uuid.UUID, brandURL string) (*VisibilityMapResult, error)
}

type VisibilityMapService interface {
	Analyze(ctx context.Context, companyID uuid.UUID, userID uuid.UUID, req *VisibilityMapRequest) (*VisibilityMapResult, error)
	GetByID(ctx context.Context, companyID uuid.UUID, id uuid.UUID) (*VisibilityMapResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *VisibilityMapListRequest) ([]*VisibilityMapResult, int, error)
}
