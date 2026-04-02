package agenttask

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// AmbassadorAction represents an AI ambassador engagement action
type AmbassadorAction struct {
	Platform    string `json:"platform"`     // chatgpt / gemini / perplexity / bing_ai
	ActionType  string `json:"action_type"`  // content_submit / fact_correct / profile_update / query_optimize
	Description string `json:"description"`
	Status      string `json:"status"`       // pending / submitted / accepted / rejected
	Impact      string `json:"impact"`       // low / medium / high
	URL         string `json:"url,omitempty"`
}

type AIAmbassadorsTask struct {
	ID              uuid.UUID       `json:"id" db:"id"`
	RunID           uuid.UUID       `json:"run_id" db:"run_id"`
	CompanyID       uuid.UUID       `json:"company_id" db:"company_id"`
	BrandURL        string          `json:"brand_url" db:"brand_url"`
	Status          string          `json:"status" db:"status"`
	TotalActions    int             `json:"total_actions" db:"total_actions"`
	Submitted       int             `json:"submitted" db:"submitted"`
	Accepted        int             `json:"accepted" db:"accepted"`
	Actions         json.RawMessage `json:"actions" db:"actions"` // []AmbassadorAction
	RawData         json.RawMessage `json:"raw_data,omitempty" db:"raw_data"`
	CreatedAt       time.Time       `json:"created_at" db:"created_at"`
	CompletedAt     *time.Time      `json:"completed_at,omitempty" db:"completed_at"`
}

type AIAmbassadorsStartRequest struct {
	BrandURL string `json:"brand_url" binding:"required"`
}

type AIAmbassadorsListRequest struct {
	Status string `form:"status"`
	Page   int    `form:"page,default=1"`
	Limit  int    `form:"limit,default=20"`
}

type AIAmbassadorsRepository interface {
	Create(ctx context.Context, t *AIAmbassadorsTask) error
	GetByID(ctx context.Context, id uuid.UUID) (*AIAmbassadorsTask, error)
	Update(ctx context.Context, t *AIAmbassadorsTask) error
	List(ctx context.Context, companyID uuid.UUID, req *AIAmbassadorsListRequest) ([]*AIAmbassadorsTask, int, error)
}

type AIAmbassadorsService interface {
	Start(ctx context.Context, companyID uuid.UUID, runID uuid.UUID, req *AIAmbassadorsStartRequest) (*AIAmbassadorsTask, error)
	GetByID(ctx context.Context, companyID uuid.UUID, id uuid.UUID) (*AIAmbassadorsTask, error)
	List(ctx context.Context, companyID uuid.UUID, req *AIAmbassadorsListRequest) ([]*AIAmbassadorsTask, int, error)
}
