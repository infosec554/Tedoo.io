package security

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// SourceChainLink represents one link in the misinformation source chain
type SourceChainLink struct {
	Step        int    `json:"step"`
	Source      string `json:"source"`      // original article, social media, AI model
	SourceType  string `json:"source_type"` // web / social / ai_model / academic
	URL         string `json:"url"`
	Snippet     string `json:"snippet"`
	Confidence  float64 `json:"confidence"` // 0.0-1.0
	DateFound   string `json:"date_found"`
}

// ForensicFinding describes a single forensic finding
type ForensicFinding struct {
	Category    string `json:"category"`    // factual_error / outdated_info / fabrication / misattribution
	Description string `json:"description"`
	Severity    string `json:"severity"`    // low / medium / high / critical
	Evidence    string `json:"evidence"`
}

type ForensicResult struct {
	ID              uuid.UUID       `json:"id" db:"id"`
	CompanyID       uuid.UUID       `json:"company_id" db:"company_id"`
	UserID          *uuid.UUID      `json:"user_id,omitempty" db:"user_id"`
	HallucinationID *uuid.UUID     `json:"hallucination_id,omitempty" db:"hallucination_id"`
	BrandURL        string          `json:"brand_url" db:"brand_url"`
	Status          string          `json:"status" db:"status"` // pending / investigating / completed / failed
	OverallScore    int             `json:"overall_score" db:"overall_score"`
	SourceChain     json.RawMessage `json:"source_chain" db:"source_chain"`   // []SourceChainLink
	Findings        json.RawMessage `json:"findings" db:"findings"`           // []ForensicFinding
	RootCause       *string         `json:"root_cause,omitempty" db:"root_cause"`
	Recommendation  *string         `json:"recommendation,omitempty" db:"recommendation"`
	RawData         json.RawMessage `json:"raw_data,omitempty" db:"raw_data"`
	CreatedAt       time.Time       `json:"created_at" db:"created_at"`
	CompletedAt     *time.Time      `json:"completed_at,omitempty" db:"completed_at"`
}

type ForensicInvestigateRequest struct {
	BrandURL        string  `json:"brand_url" binding:"required"`
	HallucinationID *string `json:"hallucination_id"`
	FalseStatement  string  `json:"false_statement" binding:"required"`
	SourceAI        string  `json:"source_ai" binding:"required,oneof=chatgpt gemini perplexity claude bing_ai other"`
}

type ForensicListRequest struct {
	Status string `form:"status"`
	Page   int    `form:"page,default=1"`
	Limit  int    `form:"limit,default=20"`
}

type ForensicRepository interface {
	Create(ctx context.Context, r *ForensicResult) error
	GetByID(ctx context.Context, id uuid.UUID) (*ForensicResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *ForensicListRequest) ([]*ForensicResult, int, error)
}

type ForensicService interface {
	Investigate(ctx context.Context, companyID uuid.UUID, userID uuid.UUID, req *ForensicInvestigateRequest) (*ForensicResult, error)
	GetByID(ctx context.Context, companyID uuid.UUID, id uuid.UUID) (*ForensicResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *ForensicListRequest) ([]*ForensicResult, int, error)
}
