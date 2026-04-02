package visibility

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// ContradictionItem represents a contradiction found across AI platforms
type ContradictionItem struct {
	PlatformA   string `json:"platform_a"`
	PlatformB   string `json:"platform_b"`
	StatementA  string `json:"statement_a"`
	StatementB  string `json:"statement_b"`
	Topic       string `json:"topic"`
	Severity    string `json:"severity"` // low / medium / high / critical
}

// SemanticCluster groups related terms/topics
type SemanticCluster struct {
	Topic     string   `json:"topic"`
	Keywords  []string `json:"keywords"`
	Score     int      `json:"score"` // 0-100
	Sentiment string   `json:"sentiment"` // positive / neutral / negative
}

type SemanticAuditorResult struct {
	ID               uuid.UUID       `json:"id" db:"id"`
	CompanyID        uuid.UUID       `json:"company_id" db:"company_id"`
	UserID           *uuid.UUID      `json:"user_id,omitempty" db:"user_id"`
	BrandURL         string          `json:"brand_url" db:"brand_url"`
	OverallScore     int             `json:"overall_score" db:"overall_score"`
	ConsistencyScore int             `json:"consistency_score" db:"consistency_score"`
	Contradictions   json.RawMessage `json:"contradictions" db:"contradictions"`     // []ContradictionItem
	SemanticClusters json.RawMessage `json:"semantic_clusters" db:"semantic_clusters"` // []SemanticCluster
	PlatformsData    json.RawMessage `json:"platforms_data" db:"platforms_data"`
	RawData          json.RawMessage `json:"raw_data,omitempty" db:"raw_data"`
	CreatedAt        time.Time       `json:"created_at" db:"created_at"`
}

type SemanticAuditorRequest struct {
	BrandURL  string   `json:"brand_url" binding:"required" example:"acme.com"`
	Platforms []string `json:"platforms" example:"[\"chatgpt\",\"gemini\",\"perplexity\",\"claude\"]"`
}

type SemanticAuditorListRequest struct {
	BrandURL string `form:"brand_url"`
	Page     int    `form:"page,default=1"`
	Limit    int    `form:"limit,default=20"`
}

type SemanticAuditorRepository interface {
	Create(ctx context.Context, result *SemanticAuditorResult) error
	GetByID(ctx context.Context, id uuid.UUID) (*SemanticAuditorResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *SemanticAuditorListRequest) ([]*SemanticAuditorResult, int, error)
	GetLatest(ctx context.Context, companyID uuid.UUID, brandURL string) (*SemanticAuditorResult, error)
}

type SemanticAuditorService interface {
	Analyze(ctx context.Context, companyID uuid.UUID, userID uuid.UUID, req *SemanticAuditorRequest) (*SemanticAuditorResult, error)
	GetByID(ctx context.Context, companyID uuid.UUID, id uuid.UUID) (*SemanticAuditorResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *SemanticAuditorListRequest) ([]*SemanticAuditorResult, int, error)
}
