package visibility

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// RegionData holds visibility data for a single geographic region
type RegionData struct {
	Region      string  `json:"region"`       // e.g. "North America", "Western Europe"
	Country     string  `json:"country"`      // ISO 3166-1 alpha-2 code e.g. "US"
	Language    string  `json:"language"`     // ISO 639-1 code e.g. "en"
	Score       int     `json:"score"`        // 0-100 visibility score
	Rank        int     `json:"rank"`         // rank vs competitors in region
	Trend       string  `json:"trend"`        // up / down / stable
	TopKeywords []string `json:"top_keywords"`
}

// LanguageData holds visibility breakdown per language
type LanguageData struct {
	Language string `json:"language"`
	Code     string `json:"code"`
	Score    int    `json:"score"`
}

type GeoGridResult struct {
	ID            uuid.UUID       `json:"id" db:"id"`
	CompanyID     uuid.UUID       `json:"company_id" db:"company_id"`
	UserID        *uuid.UUID      `json:"user_id,omitempty" db:"user_id"`
	BrandURL      string          `json:"brand_url" db:"brand_url"`
	OverallScore  int             `json:"overall_score" db:"overall_score"`
	RegionsData   json.RawMessage `json:"regions_data" db:"regions_data"`
	TopRegions    json.RawMessage `json:"top_regions" db:"top_regions"`
	WeakRegions   json.RawMessage `json:"weak_regions" db:"weak_regions"`
	LanguagesData json.RawMessage `json:"languages_data" db:"languages_data"`
	RawData       json.RawMessage `json:"raw_data,omitempty" db:"raw_data"`
	CreatedAt     time.Time       `json:"created_at" db:"created_at"`
}

type GeoGridRequest struct {
	BrandURL string   `json:"brand_url" binding:"required" example:"acme.com"`
	Regions  []string `json:"regions" example:"[\"North America\",\"Western Europe\"]"` // empty = all regions
}

type GeoGridListRequest struct {
	BrandURL string `form:"brand_url"`
	Page     int    `form:"page,default=1"`
	Limit    int    `form:"limit,default=20"`
}

type GeoGridRepository interface {
	Create(ctx context.Context, result *GeoGridResult) error
	GetByID(ctx context.Context, id uuid.UUID) (*GeoGridResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *GeoGridListRequest) ([]*GeoGridResult, int, error)
	GetLatest(ctx context.Context, companyID uuid.UUID, brandURL string) (*GeoGridResult, error)
}

type GeoGridService interface {
	Analyze(ctx context.Context, companyID uuid.UUID, userID uuid.UUID, req *GeoGridRequest) (*GeoGridResult, error)
	GetByID(ctx context.Context, companyID uuid.UUID, id uuid.UUID) (*GeoGridResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *GeoGridListRequest) ([]*GeoGridResult, int, error)
}
