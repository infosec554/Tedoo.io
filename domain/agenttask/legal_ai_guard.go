package agenttask

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// LegalViolation represents a legal/compliance violation found by the agent
type LegalViolation struct {
	Platform    string `json:"platform"`     // chatgpt / gemini / perplexity / bing_ai / claude
	Category    string `json:"category"`     // trademark / copyright / defamation / privacy / false_advertising
	Description string `json:"description"`
	Severity    string `json:"severity"`     // low / medium / high / critical
	Status      string `json:"status"`       // detected / reviewed / escalated / resolved
	Evidence    string `json:"evidence"`
	ActionItem  string `json:"action_item,omitempty"`
}

type LegalAIGuardTask struct {
	ID              uuid.UUID       `json:"id" db:"id"`
	RunID           uuid.UUID       `json:"run_id" db:"run_id"`
	CompanyID       uuid.UUID       `json:"company_id" db:"company_id"`
	BrandURL        string          `json:"brand_url" db:"brand_url"`
	Status          string          `json:"status" db:"status"`
	TotalScanned    int             `json:"total_scanned" db:"total_scanned"`
	Violations      int             `json:"violations" db:"violations"`
	RiskScore       int             `json:"risk_score" db:"risk_score"` // 0-100
	Findings        json.RawMessage `json:"findings" db:"findings"`    // []LegalViolation
	RawData         json.RawMessage `json:"raw_data,omitempty" db:"raw_data"`
	CreatedAt       time.Time       `json:"created_at" db:"created_at"`
	CompletedAt     *time.Time      `json:"completed_at,omitempty" db:"completed_at"`
}

type LegalAIGuardStartRequest struct {
	BrandURL string `json:"brand_url" binding:"required"`
}

type LegalAIGuardListRequest struct {
	Status string `form:"status"`
	Page   int    `form:"page,default=1"`
	Limit  int    `form:"limit,default=20"`
}

type LegalAIGuardRepository interface {
	Create(ctx context.Context, t *LegalAIGuardTask) error
	GetByID(ctx context.Context, id uuid.UUID) (*LegalAIGuardTask, error)
	Update(ctx context.Context, t *LegalAIGuardTask) error
	List(ctx context.Context, companyID uuid.UUID, req *LegalAIGuardListRequest) ([]*LegalAIGuardTask, int, error)
}

type LegalAIGuardService interface {
	Start(ctx context.Context, companyID uuid.UUID, runID uuid.UUID, req *LegalAIGuardStartRequest) (*LegalAIGuardTask, error)
	GetByID(ctx context.Context, companyID uuid.UUID, id uuid.UUID) (*LegalAIGuardTask, error)
	List(ctx context.Context, companyID uuid.UUID, req *LegalAIGuardListRequest) ([]*LegalAIGuardTask, int, error)
}
