package agenttask

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// SemanticInconsistency represents a semantic contradiction found by the agent
type SemanticInconsistency struct {
	Platform    string  `json:"platform"`
	Query       string  `json:"query"`
	Statement   string  `json:"statement"`
	Contradicts string  `json:"contradicts"`
	Severity    string  `json:"severity"`    // low / medium / high / critical
	Category    string  `json:"category"`    // factual / temporal / contextual / attribution
	Confidence  float64 `json:"confidence"`
}

type SemanticAuditorTask struct {
	ID              uuid.UUID       `json:"id" db:"id"`
	RunID           uuid.UUID       `json:"run_id" db:"run_id"`
	CompanyID       uuid.UUID       `json:"company_id" db:"company_id"`
	BrandURL        string          `json:"brand_url" db:"brand_url"`
	Status          string          `json:"status" db:"status"`
	TotalChecked    int             `json:"total_checked" db:"total_checked"`
	Inconsistencies int             `json:"inconsistencies" db:"inconsistencies"`
	ConsistencyRate float64         `json:"consistency_rate" db:"consistency_rate"` // 0-100%
	Findings        json.RawMessage `json:"findings" db:"findings"`                // []SemanticInconsistency
	RawData         json.RawMessage `json:"raw_data,omitempty" db:"raw_data"`
	CreatedAt       time.Time       `json:"created_at" db:"created_at"`
	CompletedAt     *time.Time      `json:"completed_at,omitempty" db:"completed_at"`
}

type SemanticAuditorStartRequest struct {
	BrandURL string   `json:"brand_url" binding:"required"`
	Queries  []string `json:"queries"`
}

type SemanticAuditorListRequest struct {
	Status string `form:"status"`
	Page   int    `form:"page,default=1"`
	Limit  int    `form:"limit,default=20"`
}

type SemanticAuditorTaskRepository interface {
	Create(ctx context.Context, t *SemanticAuditorTask) error
	GetByID(ctx context.Context, id uuid.UUID) (*SemanticAuditorTask, error)
	Update(ctx context.Context, t *SemanticAuditorTask) error
	List(ctx context.Context, companyID uuid.UUID, req *SemanticAuditorListRequest) ([]*SemanticAuditorTask, int, error)
}

type SemanticAuditorTaskService interface {
	Start(ctx context.Context, companyID uuid.UUID, runID uuid.UUID, req *SemanticAuditorStartRequest) (*SemanticAuditorTask, error)
	GetByID(ctx context.Context, companyID uuid.UUID, id uuid.UUID) (*SemanticAuditorTask, error)
	List(ctx context.Context, companyID uuid.UUID, req *SemanticAuditorListRequest) ([]*SemanticAuditorTask, int, error)
}
