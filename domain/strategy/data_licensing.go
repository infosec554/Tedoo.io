package strategy

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// DataAsset represents a monetizable data asset
type DataAsset struct {
	Type        string  `json:"type"`        // brand_data / market_intel / audience_insight / content_library
	Description string  `json:"description"`
	EstValue    float64 `json:"est_value"`   // estimated monthly value USD
	Quality     string  `json:"quality"`     // low / medium / high / premium
	Demand      string  `json:"demand"`      // low / medium / high
}

// LicensingOption describes a potential licensing model
type LicensingOption struct {
	Model         string  `json:"model"`          // subscription / per_query / one_time / revenue_share
	Description   string  `json:"description"`
	EstRevenue    float64 `json:"est_revenue"`    // estimated monthly revenue
	TargetBuyers  []string `json:"target_buyers"` // AI companies / data brokers / agencies
	Complexity    string  `json:"complexity"`     // low / medium / high
}

type DataLicensingResult struct {
	ID               uuid.UUID       `json:"id" db:"id"`
	CompanyID        uuid.UUID       `json:"company_id" db:"company_id"`
	UserID           *uuid.UUID      `json:"user_id,omitempty" db:"user_id"`
	BrandURL         string          `json:"brand_url" db:"brand_url"`
	TotalAssetValue  float64         `json:"total_asset_value" db:"total_asset_value"` // estimated total USD
	RevenuePotenial  float64         `json:"revenue_potential" db:"revenue_potential"`  // monthly estimate
	Assets           json.RawMessage `json:"assets" db:"assets"`                       // []DataAsset
	LicensingOptions json.RawMessage `json:"licensing_options" db:"licensing_options"` // []LicensingOption
	Recommendations  json.RawMessage `json:"recommendations" db:"recommendations"`
	RawData          json.RawMessage `json:"raw_data,omitempty" db:"raw_data"`
	CreatedAt        time.Time       `json:"created_at" db:"created_at"`
}

type DataLicensingRequest struct {
	BrandURL string `json:"brand_url" binding:"required"`
}

type DataLicensingListRequest struct {
	Page  int `form:"page,default=1"`
	Limit int `form:"limit,default=20"`
}

type DataLicensingRepository interface {
	Create(ctx context.Context, r *DataLicensingResult) error
	GetByID(ctx context.Context, id uuid.UUID) (*DataLicensingResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *DataLicensingListRequest) ([]*DataLicensingResult, int, error)
}

type DataLicensingService interface {
	Analyze(ctx context.Context, companyID uuid.UUID, userID uuid.UUID, req *DataLicensingRequest) (*DataLicensingResult, error)
	GetByID(ctx context.Context, companyID uuid.UUID, id uuid.UUID) (*DataLicensingResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *DataLicensingListRequest) ([]*DataLicensingResult, int, error)
}
