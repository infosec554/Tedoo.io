package visibility

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// CulturalGuideline holds content adaptation guidelines per region
type CulturalGuideline struct {
	Region      string   `json:"region"`
	Language    string   `json:"language"`
	DoList      []string `json:"do_list"`    // things to do
	DontList    []string `json:"dont_list"`  // things to avoid
	ToneAdvice  string   `json:"tone_advice"`
	KeyPhrases  []string `json:"key_phrases"` // recommended phrases
}

// AdaptationScore holds cultural fit score per region
type AdaptationScore struct {
	Region         string `json:"region"`
	Language       string `json:"language"`
	FitScore       int    `json:"fit_score"` // 0-100
	Sentiment      string `json:"sentiment"` // positive / neutral / negative
	CulturalRisks  int    `json:"cultural_risks"` // count of issues
}

type CulturalAdaptationResult struct {
	ID             uuid.UUID       `json:"id" db:"id"`
	CompanyID      uuid.UUID       `json:"company_id" db:"company_id"`
	UserID         *uuid.UUID      `json:"user_id,omitempty" db:"user_id"`
	BrandURL       string          `json:"brand_url" db:"brand_url"`
	OverallScore   int             `json:"overall_score" db:"overall_score"`
	RegionScores   json.RawMessage `json:"region_scores" db:"region_scores"`   // []AdaptationScore
	Guidelines     json.RawMessage `json:"guidelines" db:"guidelines"`         // []CulturalGuideline
	Recommendations json.RawMessage `json:"recommendations" db:"recommendations"`
	RawData        json.RawMessage `json:"raw_data,omitempty" db:"raw_data"`
	CreatedAt      time.Time       `json:"created_at" db:"created_at"`
}

type CulturalAdaptationRequest struct {
	BrandURL string   `json:"brand_url" binding:"required" example:"acme.com"`
	Regions  []string `json:"regions" example:"[\"Middle East\",\"East Asia\",\"Latin America\"]"`
}

type CulturalAdaptationListRequest struct {
	BrandURL string `form:"brand_url"`
	Page     int    `form:"page,default=1"`
	Limit    int    `form:"limit,default=20"`
}

type CulturalAdaptationRepository interface {
	Create(ctx context.Context, result *CulturalAdaptationResult) error
	GetByID(ctx context.Context, id uuid.UUID) (*CulturalAdaptationResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *CulturalAdaptationListRequest) ([]*CulturalAdaptationResult, int, error)
	GetLatest(ctx context.Context, companyID uuid.UUID, brandURL string) (*CulturalAdaptationResult, error)
}

type CulturalAdaptationService interface {
	Analyze(ctx context.Context, companyID uuid.UUID, userID uuid.UUID, req *CulturalAdaptationRequest) (*CulturalAdaptationResult, error)
	GetByID(ctx context.Context, companyID uuid.UUID, id uuid.UUID) (*CulturalAdaptationResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *CulturalAdaptationListRequest) ([]*CulturalAdaptationResult, int, error)
}
