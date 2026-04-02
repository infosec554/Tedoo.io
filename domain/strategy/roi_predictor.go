package strategy

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// ROIMetric represents a single ROI metric projection
type ROIMetric struct {
	Metric      string  `json:"metric"`       // visibility_gain / traffic_increase / conversion_lift / brand_trust
	CurrentVal  float64 `json:"current_val"`
	ProjectedVal float64 `json:"projected_val"`
	Timeframe   string  `json:"timeframe"`    // 30d / 90d / 180d / 365d
	Confidence  float64 `json:"confidence"`   // 0.0-1.0
}

// InvestmentScenario describes a possible investment path
type InvestmentScenario struct {
	Name          string  `json:"name"`           // conservative / moderate / aggressive
	MonthlyCost   float64 `json:"monthly_cost"`
	ProjectedROI  float64 `json:"projected_roi"`  // percentage
	BreakevenDays int     `json:"breakeven_days"`
	Description   string  `json:"description"`
}

type ROIPredictorResult struct {
	ID                uuid.UUID       `json:"id" db:"id"`
	CompanyID         uuid.UUID       `json:"company_id" db:"company_id"`
	UserID            *uuid.UUID      `json:"user_id,omitempty" db:"user_id"`
	BrandURL          string          `json:"brand_url" db:"brand_url"`
	CurrentROI        float64         `json:"current_roi" db:"current_roi"`             // current estimated ROI %
	ProjectedROI      float64         `json:"projected_roi" db:"projected_roi"`         // projected ROI % with optimization
	ConfidenceLevel   float64         `json:"confidence_level" db:"confidence_level"`   // 0.0-1.0
	Metrics           json.RawMessage `json:"metrics" db:"metrics"`                     // []ROIMetric
	Scenarios         json.RawMessage `json:"scenarios" db:"scenarios"`                 // []InvestmentScenario
	Recommendations   json.RawMessage `json:"recommendations" db:"recommendations"`     // []string
	RawData           json.RawMessage `json:"raw_data,omitempty" db:"raw_data"`
	CreatedAt         time.Time       `json:"created_at" db:"created_at"`
}

type ROIPredictorRequest struct {
	BrandURL      string  `json:"brand_url" binding:"required"`
	MonthlyBudget float64 `json:"monthly_budget"`
	Timeframe     string  `json:"timeframe" binding:"omitempty,oneof=30d 90d 180d 365d"`
}

type ROIPredictorListRequest struct {
	Page  int `form:"page,default=1"`
	Limit int `form:"limit,default=20"`
}

type ROIPredictorRepository interface {
	Create(ctx context.Context, r *ROIPredictorResult) error
	GetByID(ctx context.Context, id uuid.UUID) (*ROIPredictorResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *ROIPredictorListRequest) ([]*ROIPredictorResult, int, error)
}

type ROIPredictorService interface {
	Predict(ctx context.Context, companyID uuid.UUID, userID uuid.UUID, req *ROIPredictorRequest) (*ROIPredictorResult, error)
	GetByID(ctx context.Context, companyID uuid.UUID, id uuid.UUID) (*ROIPredictorResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *ROIPredictorListRequest) ([]*ROIPredictorResult, int, error)
}
