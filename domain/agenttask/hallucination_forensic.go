package agenttask

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// HallucinationEvidence represents a single hallucination finding
type HallucinationEvidence struct {
	Platform    string  `json:"platform"`     // chatgpt / gemini / perplexity / bing_ai / claude
	Query       string  `json:"query"`
	Claim       string  `json:"claim"`        // the hallucinated statement
	Truth       string  `json:"truth"`        // the verified fact
	Severity    string  `json:"severity"`     // low / medium / high / critical
	Category    string  `json:"category"`     // factual / temporal / attribution / fabrication
	Confidence  float64 `json:"confidence"`
	DetectedAt  string  `json:"detected_at"`
}

type HallucinationForensicTask struct {
	ID                uuid.UUID       `json:"id" db:"id"`
	RunID             uuid.UUID       `json:"run_id" db:"run_id"`
	CompanyID         uuid.UUID       `json:"company_id" db:"company_id"`
	BrandURL          string          `json:"brand_url" db:"brand_url"`
	Status            string          `json:"status" db:"status"`
	TotalChecked      int             `json:"total_checked" db:"total_checked"`
	Hallucinations    int             `json:"hallucinations" db:"hallucinations"`
	AccuracyRate      float64         `json:"accuracy_rate" db:"accuracy_rate"` // 0-100
	Evidences         json.RawMessage `json:"evidences" db:"evidences"`         // []HallucinationEvidence
	RawData           json.RawMessage `json:"raw_data,omitempty" db:"raw_data"`
	CreatedAt         time.Time       `json:"created_at" db:"created_at"`
	CompletedAt       *time.Time      `json:"completed_at,omitempty" db:"completed_at"`
}

type HallucinationForensicStartRequest struct {
	BrandURL string   `json:"brand_url" binding:"required"`
	Queries  []string `json:"queries"`
}

type HallucinationForensicListRequest struct {
	Status string `form:"status"`
	Page   int    `form:"page,default=1"`
	Limit  int    `form:"limit,default=20"`
}

type HallucinationForensicRepository interface {
	Create(ctx context.Context, t *HallucinationForensicTask) error
	GetByID(ctx context.Context, id uuid.UUID) (*HallucinationForensicTask, error)
	Update(ctx context.Context, t *HallucinationForensicTask) error
	List(ctx context.Context, companyID uuid.UUID, req *HallucinationForensicListRequest) ([]*HallucinationForensicTask, int, error)
}

type HallucinationForensicService interface {
	Start(ctx context.Context, companyID uuid.UUID, runID uuid.UUID, req *HallucinationForensicStartRequest) (*HallucinationForensicTask, error)
	GetByID(ctx context.Context, companyID uuid.UUID, id uuid.UUID) (*HallucinationForensicTask, error)
	List(ctx context.Context, companyID uuid.UUID, req *HallucinationForensicListRequest) ([]*HallucinationForensicTask, int, error)
}
