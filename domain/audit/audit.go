package audit

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type AuditResult struct {
	ID           uuid.UUID   `json:"id" db:"id"`
	BrandURL     string      `json:"brand_url" db:"brand_url"`
	UserID       *uuid.UUID  `json:"user_id,omitempty" db:"user_id"`
	CompanyID    *uuid.UUID  `json:"company_id,omitempty" db:"company_id"`
	FunctionSlug string      `json:"function_slug,omitempty" db:"function_slug"`
	AEOScore     int         `json:"aeo_score" db:"aeo_score"`
	GEOScore     int         `json:"geo_score" db:"geo_score"`
	DVIScore     int         `json:"dvi_score" db:"dvi_score"`
	BlindSpots   interface{} `json:"blind_spots" swaggertype:"object" db:"blind_spots"`
	CreatedAt    time.Time   `json:"created_at" db:"created_at"`
}

type AuditRepository interface {
	Create(ctx context.Context, audit *AuditResult) error
	GetByID(ctx context.Context, id uuid.UUID) (*AuditResult, error)
}
