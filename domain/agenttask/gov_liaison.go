package agenttask

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// GovRegulation represents a government/regulatory finding
type GovRegulation struct {
	Authority   string `json:"authority"`    // EU_AI_Act / FTC / GDPR / CCPA / other
	Regulation  string `json:"regulation"`
	Status      string `json:"status"`       // compliant / non_compliant / review_needed / not_applicable
	Description string `json:"description"`
	Deadline    string `json:"deadline,omitempty"`
	ActionItem  string `json:"action_item,omitempty"`
}

type GovLiaisonTask struct {
	ID              uuid.UUID       `json:"id" db:"id"`
	RunID           uuid.UUID       `json:"run_id" db:"run_id"`
	CompanyID       uuid.UUID       `json:"company_id" db:"company_id"`
	BrandURL        string          `json:"brand_url" db:"brand_url"`
	Status          string          `json:"status" db:"status"`
	ComplianceScore int             `json:"compliance_score" db:"compliance_score"` // 0-100
	TotalChecks     int             `json:"total_checks" db:"total_checks"`
	Issues          int             `json:"issues" db:"issues"`
	Regulations     json.RawMessage `json:"regulations" db:"regulations"` // []GovRegulation
	RawData         json.RawMessage `json:"raw_data,omitempty" db:"raw_data"`
	CreatedAt       time.Time       `json:"created_at" db:"created_at"`
	CompletedAt     *time.Time      `json:"completed_at,omitempty" db:"completed_at"`
}

type GovLiaisonStartRequest struct {
	BrandURL string `json:"brand_url" binding:"required"`
}

type GovLiaisonListRequest struct {
	Status string `form:"status"`
	Page   int    `form:"page,default=1"`
	Limit  int    `form:"limit,default=20"`
}

type GovLiaisonRepository interface {
	Create(ctx context.Context, t *GovLiaisonTask) error
	GetByID(ctx context.Context, id uuid.UUID) (*GovLiaisonTask, error)
	Update(ctx context.Context, t *GovLiaisonTask) error
	List(ctx context.Context, companyID uuid.UUID, req *GovLiaisonListRequest) ([]*GovLiaisonTask, int, error)
}

type GovLiaisonService interface {
	Start(ctx context.Context, companyID uuid.UUID, runID uuid.UUID, req *GovLiaisonStartRequest) (*GovLiaisonTask, error)
	GetByID(ctx context.Context, companyID uuid.UUID, id uuid.UUID) (*GovLiaisonTask, error)
	List(ctx context.Context, companyID uuid.UUID, req *GovLiaisonListRequest) ([]*GovLiaisonTask, int, error)
}
