package strategy

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// RiskFactor represents a single reputation risk
type RiskFactor struct {
	Category    string  `json:"category"`    // hallucination / negative_sentiment / competitor_attack / data_leak
	Description string  `json:"description"`
	Severity    string  `json:"severity"`    // low / medium / high / critical
	Probability float64 `json:"probability"` // 0.0-1.0
	Impact      string  `json:"impact"`      // estimated business impact
}

// CoverageItem represents an insurance-like coverage recommendation
type CoverageItem struct {
	Type        string `json:"type"`        // monitoring / alert / auto_response / legal
	Description string `json:"description"`
	Priority    string `json:"priority"`    // low / medium / high
	Status      string `json:"status"`      // recommended / active / dismissed
}

type ReputationInsuranceResult struct {
	ID              uuid.UUID       `json:"id" db:"id"`
	CompanyID       uuid.UUID       `json:"company_id" db:"company_id"`
	UserID          *uuid.UUID      `json:"user_id,omitempty" db:"user_id"`
	BrandURL        string          `json:"brand_url" db:"brand_url"`
	RiskScore       int             `json:"risk_score" db:"risk_score"`           // 0-100 (higher = more risk)
	CoverageScore   int             `json:"coverage_score" db:"coverage_score"`   // 0-100 (higher = better coverage)
	RiskFactors     json.RawMessage `json:"risk_factors" db:"risk_factors"`       // []RiskFactor
	CoverageItems   json.RawMessage `json:"coverage_items" db:"coverage_items"`   // []CoverageItem
	Recommendations json.RawMessage `json:"recommendations" db:"recommendations"` // []string
	RawData         json.RawMessage `json:"raw_data,omitempty" db:"raw_data"`
	CreatedAt       time.Time       `json:"created_at" db:"created_at"`
}

type ReputationInsuranceRequest struct {
	BrandURL string `json:"brand_url" binding:"required"`
}

type ReputationInsuranceListRequest struct {
	Page  int `form:"page,default=1"`
	Limit int `form:"limit,default=20"`
}

type ReputationInsuranceRepository interface {
	Create(ctx context.Context, r *ReputationInsuranceResult) error
	GetByID(ctx context.Context, id uuid.UUID) (*ReputationInsuranceResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *ReputationInsuranceListRequest) ([]*ReputationInsuranceResult, int, error)
}

type ReputationInsuranceService interface {
	Assess(ctx context.Context, companyID uuid.UUID, userID uuid.UUID, req *ReputationInsuranceRequest) (*ReputationInsuranceResult, error)
	GetByID(ctx context.Context, companyID uuid.UUID, id uuid.UUID) (*ReputationInsuranceResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *ReputationInsuranceListRequest) ([]*ReputationInsuranceResult, int, error)
}
