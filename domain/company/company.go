package company

import (
	"context"
	"time"
)

type Company struct {
	ID               string    `json:"id" example:"123e4567-e89b-12d3-a456-426614174000"`
	Name             string    `json:"name" example:"Acme Corp"`
	Domain           string    `json:"domain" example:"acme.com"`
	SubscriptionPlan string    `json:"subscription_plan" example:"free"`
	CreatedAt        time.Time `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt        time.Time `json:"updated_at" example:"2023-01-01T00:00:00Z"`
}

type CompanyRepository interface {
	Create(ctx context.Context, company *Company) error
	GetByID(ctx context.Context, id string) (*Company, error)
	Update(ctx context.Context, company *Company) error
}

type UpdateCompanyRequest struct {
	Name   string `json:"name" binding:"omitempty" example:"Acme Corp"`
	Domain string `json:"domain" binding:"omitempty" example:"acme.com"`
}
