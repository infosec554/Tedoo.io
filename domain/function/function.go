package function

import (
	"context"
	"time"
)

type Function struct {
	ID           string    `json:"id" db:"id"`
	Slug         string    `json:"slug" db:"slug"`
	Name         string    `json:"name" db:"name"`
	Description  string    `json:"description" db:"description"`
	Block        string    `json:"block" db:"block"`
	BlockNumber  int       `json:"block_number" db:"block_number"`
	OrderInBlock int       `json:"order_in_block" db:"order_in_block"`
	RequiredPlan string    `json:"required_plan" db:"required_plan"`
	IsActive     bool      `json:"is_active" db:"is_active"`
	Icon         string    `json:"icon" db:"icon"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

type ListRequest struct {
	Block        string `form:"block"`
	RequiredPlan string `form:"required_plan"`
	IsActive     *bool  `form:"is_active"`
}

type Repository interface {
	List(ctx context.Context, req *ListRequest) ([]*Function, error)
	GetBySlug(ctx context.Context, slug string) (*Function, error)
}

type Service interface {
	List(ctx context.Context, req *ListRequest, companyPlan string) ([]*Function, error)
	GetBySlug(ctx context.Context, slug string) (*Function, error)
}
