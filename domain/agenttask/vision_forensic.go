package agenttask

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// VisionForensicItem represents a single visual forensic finding
type VisionForensicItem struct {
	ImageURL    string  `json:"image_url"`
	Source      string  `json:"source"`       // ai_generated / stock / original / manipulated
	Platform    string  `json:"platform"`     // chatgpt / gemini / bing_ai / web
	Confidence  float64 `json:"confidence"`   // 0.0-1.0
	Description string  `json:"description"`
	IsAuthentic bool    `json:"is_authentic"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

type VisionForensicTask struct {
	ID          uuid.UUID       `json:"id" db:"id"`
	RunID       uuid.UUID       `json:"run_id" db:"run_id"`
	CompanyID   uuid.UUID       `json:"company_id" db:"company_id"`
	BrandURL    string          `json:"brand_url" db:"brand_url"`
	Status      string          `json:"status" db:"status"` // pending / running / completed / failed
	TotalImages int             `json:"total_images" db:"total_images"`
	Authentic   int             `json:"authentic" db:"authentic"`
	Suspicious  int             `json:"suspicious" db:"suspicious"`
	Findings    json.RawMessage `json:"findings" db:"findings"` // []VisionForensicItem
	RawData     json.RawMessage `json:"raw_data,omitempty" db:"raw_data"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
	CompletedAt *time.Time      `json:"completed_at,omitempty" db:"completed_at"`
}

type VisionForensicStartRequest struct {
	BrandURL string `json:"brand_url" binding:"required"`
}

type VisionForensicListRequest struct {
	Status string `form:"status"`
	Page   int    `form:"page,default=1"`
	Limit  int    `form:"limit,default=20"`
}

type VisionForensicRepository interface {
	Create(ctx context.Context, t *VisionForensicTask) error
	GetByID(ctx context.Context, id uuid.UUID) (*VisionForensicTask, error)
	Update(ctx context.Context, t *VisionForensicTask) error
	List(ctx context.Context, companyID uuid.UUID, req *VisionForensicListRequest) ([]*VisionForensicTask, int, error)
}

type VisionForensicService interface {
	Start(ctx context.Context, companyID uuid.UUID, runID uuid.UUID, req *VisionForensicStartRequest) (*VisionForensicTask, error)
	GetByID(ctx context.Context, companyID uuid.UUID, id uuid.UUID) (*VisionForensicTask, error)
	List(ctx context.Context, companyID uuid.UUID, req *VisionForensicListRequest) ([]*VisionForensicTask, int, error)
}
