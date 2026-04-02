package security

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// BlockedStatement represents a false AI statement that has been blocked
type BlockedStatement struct {
	ID              uuid.UUID       `json:"id" db:"id"`
	CompanyID       uuid.UUID       `json:"company_id" db:"company_id"`
	UserID          *uuid.UUID      `json:"user_id,omitempty" db:"user_id"`
	HallucinationID *uuid.UUID     `json:"hallucination_id,omitempty" db:"hallucination_id"`
	SourceAI        string          `json:"source_ai" db:"source_ai"`
	FalseStatement  string          `json:"false_statement" db:"false_statement"`
	VerifiedFact    *string         `json:"verified_fact,omitempty" db:"verified_fact"`
	BrandURL        string          `json:"brand_url" db:"brand_url"`
	Severity        string          `json:"severity" db:"severity"`
	Status          string          `json:"status" db:"status"` // blocked / replaced / pending_review
	BlockedBy       string          `json:"blocked_by" db:"blocked_by"` // auto / manual
	Evidence        json.RawMessage `json:"evidence" db:"evidence"`
	CreatedAt       time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at" db:"updated_at"`
}

type BlockRequest struct {
	HallucinationID *string         `json:"hallucination_id"`
	SourceAI        string          `json:"source_ai" binding:"required,oneof=chatgpt gemini perplexity claude bing_ai other"`
	FalseStatement  string          `json:"false_statement" binding:"required"`
	BrandURL        string          `json:"brand_url" binding:"required"`
	Severity        string          `json:"severity" binding:"required,oneof=low medium high critical"`
	Evidence        json.RawMessage `json:"evidence"`
}

type ReplaceRequest struct {
	ID           string `json:"id" binding:"required"`
	VerifiedFact string `json:"verified_fact" binding:"required"`
}

type ShieldListRequest struct {
	Status   string `form:"status"`
	Severity string `form:"severity"`
	SourceAI string `form:"source_ai"`
	Page     int    `form:"page,default=1"`
	Limit    int    `form:"limit,default=20"`
}

type ShieldStats struct {
	TotalBlocked   int            `json:"total_blocked"`
	TotalReplaced  int            `json:"total_replaced"`
	PendingReview  int            `json:"pending_review"`
	BySeverity     map[string]int `json:"by_severity"`
	BySourceAI     map[string]int `json:"by_source_ai"`
}

type ShieldRepository interface {
	Create(ctx context.Context, s *BlockedStatement) error
	GetByID(ctx context.Context, id uuid.UUID) (*BlockedStatement, error)
	List(ctx context.Context, companyID uuid.UUID, req *ShieldListRequest) ([]*BlockedStatement, int, error)
	UpdateVerifiedFact(ctx context.Context, id uuid.UUID, verifiedFact string) error
	GetStats(ctx context.Context, companyID uuid.UUID) (*ShieldStats, error)
}

type ShieldService interface {
	Block(ctx context.Context, companyID uuid.UUID, userID uuid.UUID, req *BlockRequest) (*BlockedStatement, error)
	Replace(ctx context.Context, companyID uuid.UUID, req *ReplaceRequest) (*BlockedStatement, error)
	List(ctx context.Context, companyID uuid.UUID, req *ShieldListRequest) ([]*BlockedStatement, int, error)
	GetByID(ctx context.Context, companyID uuid.UUID, id uuid.UUID) (*BlockedStatement, error)
	GetStats(ctx context.Context, companyID uuid.UUID) (*ShieldStats, error)
}
