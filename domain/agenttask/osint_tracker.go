package agenttask

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// OSINTFinding represents a single OSINT intelligence finding
type OSINTFinding struct {
	Source      string  `json:"source"`       // web / social / forum / news / dark_web
	URL         string  `json:"url"`
	Title       string  `json:"title"`
	Snippet     string  `json:"snippet"`
	Sentiment   string  `json:"sentiment"`    // positive / neutral / negative
	Relevance   float64 `json:"relevance"`    // 0.0-1.0
	ThreatLevel string  `json:"threat_level"` // none / low / medium / high / critical
	FoundAt     string  `json:"found_at"`
}

type OSINTTrackerTask struct {
	ID            uuid.UUID       `json:"id" db:"id"`
	RunID         uuid.UUID       `json:"run_id" db:"run_id"`
	CompanyID     uuid.UUID       `json:"company_id" db:"company_id"`
	BrandURL      string          `json:"brand_url" db:"brand_url"`
	Status        string          `json:"status" db:"status"`
	TotalFindings int             `json:"total_findings" db:"total_findings"`
	Threats       int             `json:"threats" db:"threats"`
	Mentions      int             `json:"mentions" db:"mentions"`
	Findings      json.RawMessage `json:"findings" db:"findings"` // []OSINTFinding
	RawData       json.RawMessage `json:"raw_data,omitempty" db:"raw_data"`
	CreatedAt     time.Time       `json:"created_at" db:"created_at"`
	CompletedAt   *time.Time      `json:"completed_at,omitempty" db:"completed_at"`
}

type OSINTTrackerStartRequest struct {
	BrandURL string   `json:"brand_url" binding:"required"`
	Keywords []string `json:"keywords"`
}

type OSINTTrackerListRequest struct {
	Status string `form:"status"`
	Page   int    `form:"page,default=1"`
	Limit  int    `form:"limit,default=20"`
}

type OSINTTrackerRepository interface {
	Create(ctx context.Context, t *OSINTTrackerTask) error
	GetByID(ctx context.Context, id uuid.UUID) (*OSINTTrackerTask, error)
	Update(ctx context.Context, t *OSINTTrackerTask) error
	List(ctx context.Context, companyID uuid.UUID, req *OSINTTrackerListRequest) ([]*OSINTTrackerTask, int, error)
}

type OSINTTrackerService interface {
	Start(ctx context.Context, companyID uuid.UUID, runID uuid.UUID, req *OSINTTrackerStartRequest) (*OSINTTrackerTask, error)
	GetByID(ctx context.Context, companyID uuid.UUID, id uuid.UUID) (*OSINTTrackerTask, error)
	List(ctx context.Context, companyID uuid.UUID, req *OSINTTrackerListRequest) ([]*OSINTTrackerTask, int, error)
}
