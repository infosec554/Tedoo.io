package security

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// BiasCategory describes a specific bias found in AI responses
type BiasCategory struct {
	Category    string  `json:"category"`    // geographic / cultural / gender / racial / political / commercial
	Description string  `json:"description"`
	Severity    string  `json:"severity"`    // low / medium / high / critical
	Score       float64 `json:"score"`       // 0.0-1.0 (1 = extreme bias)
	Examples    []string `json:"examples"`
	Platform    string  `json:"platform"`
}

// PlatformBiasScore holds bias assessment per AI platform
type PlatformBiasScore struct {
	Platform   string  `json:"platform"`
	BiasScore  float64 `json:"bias_score"` // 0.0-1.0
	Categories []string `json:"categories"` // which bias types found
	Verdict    string  `json:"verdict"`    // unbiased / slight / moderate / severe
}

type ZeroBiasResult struct {
	ID             uuid.UUID       `json:"id" db:"id"`
	CompanyID      uuid.UUID       `json:"company_id" db:"company_id"`
	UserID         *uuid.UUID      `json:"user_id,omitempty" db:"user_id"`
	BrandURL       string          `json:"brand_url" db:"brand_url"`
	OverallScore   int             `json:"overall_score" db:"overall_score"` // 0-100 (100=unbiased)
	BiasScore      float64         `json:"bias_score" db:"bias_score"`      // 0.0-1.0 (0=unbiased)
	Categories     json.RawMessage `json:"categories" db:"categories"`       // []BiasCategory
	PlatformScores json.RawMessage `json:"platform_scores" db:"platform_scores"` // []PlatformBiasScore
	Verdict        string          `json:"verdict" db:"verdict"` // unbiased / slight / moderate / severe
	RawData        json.RawMessage `json:"raw_data,omitempty" db:"raw_data"`
	CreatedAt      time.Time       `json:"created_at" db:"created_at"`
}

type ZeroBiasCheckRequest struct {
	BrandURL  string   `json:"brand_url" binding:"required"`
	Platforms []string `json:"platforms"`
}

type ZeroBiasListRequest struct {
	BrandURL string `form:"brand_url"`
	Page     int    `form:"page,default=1"`
	Limit    int    `form:"limit,default=20"`
}

type ZeroBiasRepository interface {
	Create(ctx context.Context, r *ZeroBiasResult) error
	GetByID(ctx context.Context, id uuid.UUID) (*ZeroBiasResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *ZeroBiasListRequest) ([]*ZeroBiasResult, int, error)
}

type ZeroBiasService interface {
	Check(ctx context.Context, companyID uuid.UUID, userID uuid.UUID, req *ZeroBiasCheckRequest) (*ZeroBiasResult, error)
	GetByID(ctx context.Context, companyID uuid.UUID, id uuid.UUID) (*ZeroBiasResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *ZeroBiasListRequest) ([]*ZeroBiasResult, int, error)
}
