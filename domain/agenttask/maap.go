package agenttask

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// MAAPStep represents a single step in the Multi-Agent Action Plan
type MAAPStep struct {
	Order       int      `json:"order"`
	AgentType   string   `json:"agent_type"`   // vision_forensic / semantic_auditor / osint_tracker / gov_liaison / predictive_coord / ai_ambassadors
	Action      string   `json:"action"`
	Description string   `json:"description"`
	Priority    string   `json:"priority"`     // low / medium / high / critical
	Status      string   `json:"status"`       // pending / in_progress / completed / skipped
	Dependencies []int   `json:"dependencies"` // order numbers of dependent steps
	EstDuration string   `json:"est_duration"` // e.g. "2h", "1d"
}

type MAAPTask struct {
	ID             uuid.UUID       `json:"id" db:"id"`
	RunID          uuid.UUID       `json:"run_id" db:"run_id"`
	CompanyID      uuid.UUID       `json:"company_id" db:"company_id"`
	BrandURL       string          `json:"brand_url" db:"brand_url"`
	Status         string          `json:"status" db:"status"`
	TotalSteps     int             `json:"total_steps" db:"total_steps"`
	CompletedSteps int             `json:"completed_steps" db:"completed_steps"`
	OverallScore   int             `json:"overall_score" db:"overall_score"` // 0-100 readiness
	Steps          json.RawMessage `json:"steps" db:"steps"`                // []MAAPStep
	RawData        json.RawMessage `json:"raw_data,omitempty" db:"raw_data"`
	CreatedAt      time.Time       `json:"created_at" db:"created_at"`
	CompletedAt    *time.Time      `json:"completed_at,omitempty" db:"completed_at"`
}

type MAAPStartRequest struct {
	BrandURL string `json:"brand_url" binding:"required"`
}

type MAAPListRequest struct {
	Status string `form:"status"`
	Page   int    `form:"page,default=1"`
	Limit  int    `form:"limit,default=20"`
}

type MAAPRepository interface {
	Create(ctx context.Context, t *MAAPTask) error
	GetByID(ctx context.Context, id uuid.UUID) (*MAAPTask, error)
	Update(ctx context.Context, t *MAAPTask) error
	List(ctx context.Context, companyID uuid.UUID, req *MAAPListRequest) ([]*MAAPTask, int, error)
}

type MAAPService interface {
	Start(ctx context.Context, companyID uuid.UUID, runID uuid.UUID, req *MAAPStartRequest) (*MAAPTask, error)
	GetByID(ctx context.Context, companyID uuid.UUID, id uuid.UUID) (*MAAPTask, error)
	List(ctx context.Context, companyID uuid.UUID, req *MAAPListRequest) ([]*MAAPTask, int, error)
}
