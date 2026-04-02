package hallucination

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Hallucination struct {
	ID          uuid.UUID       `json:"id" db:"id"`
	CompanyID   uuid.UUID       `json:"company_id" db:"company_id"`
	BrandURL    string          `json:"brand_url" db:"brand_url"`
	SourceAI    string          `json:"source_ai" db:"source_ai"`
	Content     string          `json:"content" db:"content"`
	ContextURL  *string         `json:"context_url,omitempty" db:"context_url"`
	Severity    string          `json:"severity" db:"severity"`
	Status      string          `json:"status" db:"status"`
	Metadata    json.RawMessage `json:"metadata" db:"metadata"`
	DetectedAt  time.Time       `json:"detected_at" db:"detected_at"`
	ResolvedAt  *time.Time      `json:"resolved_at,omitempty" db:"resolved_at"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at" db:"updated_at"`
}

type ReportRequest struct {
	BrandURL   string          `json:"brand_url" binding:"required"`
	SourceAI   string          `json:"source_ai" binding:"required,oneof=chatgpt gemini perplexity claude bing_ai other"`
	Content    string          `json:"content" binding:"required"`
	ContextURL string          `json:"context_url"`
	Severity   string          `json:"severity" binding:"required,oneof=low medium high critical"`
	Metadata   json.RawMessage `json:"metadata"`
}

type UpdateStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=detected reported disputing resolved false_positive"`
}

type ListRequest struct {
	Status   string `form:"status"`
	Severity string `form:"severity"`
	SourceAI string `form:"source_ai"`
	Page     int    `form:"page,default=1"`
	Limit    int    `form:"limit,default=20"`
}

// GlobalStats used for WebSocket broadcast
type GlobalStats struct {
	TotalDetected    int            `json:"total_detected"`
	TotalResolved    int            `json:"total_resolved"`
	BySeverity       map[string]int `json:"by_severity"`
	BySourceAI       map[string]int `json:"by_source_ai"`
	RecentlyDetected []*Hallucination `json:"recently_detected"`
}

type Repository interface {
	Create(ctx context.Context, h *Hallucination) error
	GetByID(ctx context.Context, id uuid.UUID) (*Hallucination, error)
	List(ctx context.Context, companyID uuid.UUID, req *ListRequest) ([]*Hallucination, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status string, resolvedAt *time.Time) error
	GetGlobalStats(ctx context.Context, companyID uuid.UUID) (*GlobalStats, error)
}

type Service interface {
	Report(ctx context.Context, companyID uuid.UUID, req *ReportRequest) (*Hallucination, error)
	GetByID(ctx context.Context, companyID uuid.UUID, id uuid.UUID) (*Hallucination, error)
	List(ctx context.Context, companyID uuid.UUID, req *ListRequest) ([]*Hallucination, error)
	UpdateStatus(ctx context.Context, companyID uuid.UUID, id uuid.UUID, req *UpdateStatusRequest) (*Hallucination, error)
	GetGlobalStats(ctx context.Context, companyID uuid.UUID) (*GlobalStats, error)
}
