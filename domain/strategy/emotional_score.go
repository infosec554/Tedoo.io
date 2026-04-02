package strategy

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// EmotionBreakdown represents sentiment analysis per emotion
type EmotionBreakdown struct {
	Emotion    string  `json:"emotion"`    // trust / joy / surprise / fear / anger / sadness / disgust / anticipation
	Score      float64 `json:"score"`      // 0.0-1.0
	Mentions   int     `json:"mentions"`
	Trend      string  `json:"trend"`      // up / stable / down
	SampleText string  `json:"sample_text"`
}

// PlatformEmotion shows emotional score per AI platform
type PlatformEmotion struct {
	Platform       string  `json:"platform"`
	OverallScore   float64 `json:"overall_score"`
	DominantEmotion string `json:"dominant_emotion"`
	Confidence     float64 `json:"confidence"`
}

type EmotionalScoreResult struct {
	ID               uuid.UUID       `json:"id" db:"id"`
	CompanyID        uuid.UUID       `json:"company_id" db:"company_id"`
	UserID           *uuid.UUID      `json:"user_id,omitempty" db:"user_id"`
	BrandURL         string          `json:"brand_url" db:"brand_url"`
	OverallScore     float64         `json:"overall_score" db:"overall_score"`         // 0-100
	DominantEmotion  string          `json:"dominant_emotion" db:"dominant_emotion"`
	SentimentBalance float64         `json:"sentiment_balance" db:"sentiment_balance"` // -1.0 to 1.0
	Emotions         json.RawMessage `json:"emotions" db:"emotions"`                   // []EmotionBreakdown
	Platforms        json.RawMessage `json:"platforms" db:"platforms"`                  // []PlatformEmotion
	Recommendations  json.RawMessage `json:"recommendations" db:"recommendations"`
	RawData          json.RawMessage `json:"raw_data,omitempty" db:"raw_data"`
	CreatedAt        time.Time       `json:"created_at" db:"created_at"`
}

type EmotionalScoreRequest struct {
	BrandURL string `json:"brand_url" binding:"required"`
}

type EmotionalScoreListRequest struct {
	Page  int `form:"page,default=1"`
	Limit int `form:"limit,default=20"`
}

type EmotionalScoreRepository interface {
	Create(ctx context.Context, r *EmotionalScoreResult) error
	GetByID(ctx context.Context, id uuid.UUID) (*EmotionalScoreResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *EmotionalScoreListRequest) ([]*EmotionalScoreResult, int, error)
}

type EmotionalScoreService interface {
	Analyze(ctx context.Context, companyID uuid.UUID, userID uuid.UUID, req *EmotionalScoreRequest) (*EmotionalScoreResult, error)
	GetByID(ctx context.Context, companyID uuid.UUID, id uuid.UUID) (*EmotionalScoreResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *EmotionalScoreListRequest) ([]*EmotionalScoreResult, int, error)
}
