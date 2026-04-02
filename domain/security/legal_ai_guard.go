package security

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// VerifiedFact holds a single fact verification result
type VerifiedFact struct {
	Claim      string  `json:"claim"`
	IsVerified bool    `json:"is_verified"`
	Source     string  `json:"source"`
	Confidence float64 `json:"confidence"` // 0.0-1.0
	Notes      string  `json:"notes"`
}

// WatermarkInfo holds digital watermark details
type WatermarkInfo struct {
	Algorithm  string `json:"algorithm"`  // sha256 / pgp / blockchain
	Hash       string `json:"hash"`
	Timestamp  string `json:"timestamp"`
	SignedBy   string `json:"signed_by"`
}

type LegalGuardResult struct {
	ID              uuid.UUID       `json:"id" db:"id"`
	CompanyID       uuid.UUID       `json:"company_id" db:"company_id"`
	UserID          *uuid.UUID      `json:"user_id,omitempty" db:"user_id"`
	BrandURL        string          `json:"brand_url" db:"brand_url"`
	ResultType      string          `json:"result_type" db:"result_type"` // verification / watermark / certificate
	OverallScore    int             `json:"overall_score" db:"overall_score"`
	VerifiedFacts   json.RawMessage `json:"verified_facts" db:"verified_facts"`     // []VerifiedFact
	WatermarkData   json.RawMessage `json:"watermark_data" db:"watermark_data"`     // WatermarkInfo
	CertificateData json.RawMessage `json:"certificate_data" db:"certificate_data"` // cert details
	Status          string          `json:"status" db:"status"` // pending / completed / failed
	RawData         json.RawMessage `json:"raw_data,omitempty" db:"raw_data"`
	CreatedAt       time.Time       `json:"created_at" db:"created_at"`
}

type VerifyFactsRequest struct {
	BrandURL string   `json:"brand_url" binding:"required"`
	Claims   []string `json:"claims" binding:"required"`
}

type AddWatermarkRequest struct {
	BrandURL string `json:"brand_url" binding:"required"`
	Content  string `json:"content" binding:"required"`
}

type LegalGuardListRequest struct {
	ResultType string `form:"result_type"`
	Page       int    `form:"page,default=1"`
	Limit      int    `form:"limit,default=20"`
}

type LegalGuardRepository interface {
	Create(ctx context.Context, r *LegalGuardResult) error
	GetByID(ctx context.Context, id uuid.UUID) (*LegalGuardResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *LegalGuardListRequest) ([]*LegalGuardResult, int, error)
}

type LegalGuardService interface {
	VerifyFacts(ctx context.Context, companyID uuid.UUID, userID uuid.UUID, req *VerifyFactsRequest) (*LegalGuardResult, error)
	AddWatermark(ctx context.Context, companyID uuid.UUID, userID uuid.UUID, req *AddWatermarkRequest) (*LegalGuardResult, error)
	GetCertificate(ctx context.Context, companyID uuid.UUID, brandURL string) (*LegalGuardResult, error)
	GetByID(ctx context.Context, companyID uuid.UUID, id uuid.UUID) (*LegalGuardResult, error)
	List(ctx context.Context, companyID uuid.UUID, req *LegalGuardListRequest) ([]*LegalGuardResult, int, error)
}
