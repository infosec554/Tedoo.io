package agenttask

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// PredictiveSignal represents a predicted trend or event
type PredictiveSignal struct {
	Category    string  `json:"category"`    // market_shift / competitor_move / algorithm_change / sentiment_shift
	Description string  `json:"description"`
	Probability float64 `json:"probability"` // 0.0-1.0
	Impact      string  `json:"impact"`      // low / medium / high / critical
	Timeframe   string  `json:"timeframe"`   // days / weeks / months
	Action      string  `json:"action"`      // recommended action
}

type PredictiveCoordTask struct {
	ID             uuid.UUID       `json:"id" db:"id"`
	RunID          uuid.UUID       `json:"run_id" db:"run_id"`
	CompanyID      uuid.UUID       `json:"company_id" db:"company_id"`
	BrandURL       string          `json:"brand_url" db:"brand_url"`
	Status         string          `json:"status" db:"status"`
	TotalSignals   int             `json:"total_signals" db:"total_signals"`
	HighPriority   int             `json:"high_priority" db:"high_priority"`
	ReadinessScore int             `json:"readiness_score" db:"readiness_score"` // 0-100
	Signals        json.RawMessage `json:"signals" db:"signals"`                // []PredictiveSignal
	RawData        json.RawMessage `json:"raw_data,omitempty" db:"raw_data"`
	CreatedAt      time.Time       `json:"created_at" db:"created_at"`
	CompletedAt    *time.Time      `json:"completed_at,omitempty" db:"completed_at"`
}

type PredictiveCoordStartRequest struct {
	BrandURL string `json:"brand_url" binding:"required"`
}

type PredictiveCoordListRequest struct {
	Status string `form:"status"`
	Page   int    `form:"page,default=1"`
	Limit  int    `form:"limit,default=20"`
}

type PredictiveCoordRepository interface {
	Create(ctx context.Context, t *PredictiveCoordTask) error
	GetByID(ctx context.Context, id uuid.UUID) (*PredictiveCoordTask, error)
	Update(ctx context.Context, t *PredictiveCoordTask) error
	List(ctx context.Context, companyID uuid.UUID, req *PredictiveCoordListRequest) ([]*PredictiveCoordTask, int, error)
}

type PredictiveCoordService interface {
	Start(ctx context.Context, companyID uuid.UUID, runID uuid.UUID, req *PredictiveCoordStartRequest) (*PredictiveCoordTask, error)
	GetByID(ctx context.Context, companyID uuid.UUID, id uuid.UUID) (*PredictiveCoordTask, error)
	List(ctx context.Context, companyID uuid.UUID, req *PredictiveCoordListRequest) ([]*PredictiveCoordTask, int, error)
}
