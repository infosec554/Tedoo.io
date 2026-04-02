package knowledge

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type GraphNode struct {
	ID         uuid.UUID       `json:"id" db:"id"`
	CompanyID  uuid.UUID       `json:"company_id" db:"company_id"`
	EntityType string          `json:"entity_type" db:"entity_type"`
	EntityName string          `json:"entity_name" db:"entity_name"`
	Properties json.RawMessage `json:"properties" db:"properties"`
	Relations  json.RawMessage `json:"relations" db:"relations"`
	Source     *string         `json:"source,omitempty" db:"source"`
	Confidence float64         `json:"confidence" db:"confidence"`
	IsVerified bool            `json:"is_verified" db:"is_verified"`
	CreatedAt  time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at" db:"updated_at"`
}

type Relation struct {
	EntityID     uuid.UUID `json:"entity_id"`
	RelationType string    `json:"relation_type"`
	Weight       float64   `json:"weight"`
}

type CreateNodeRequest struct {
	EntityType string          `json:"entity_type" binding:"required"`
	EntityName string          `json:"entity_name" binding:"required"`
	Properties json.RawMessage `json:"properties"`
	Relations  []Relation      `json:"relations"`
	Source     string          `json:"source"`
	Confidence float64         `json:"confidence"`
}

type SearchRequest struct {
	Query      string  `form:"q" binding:"required"`
	EntityType string  `form:"entity_type"`
	Limit      int     `form:"limit,default=10"`
	Threshold  float64 `form:"threshold,default=0.7"`
}

type Repository interface {
	Create(ctx context.Context, node *GraphNode, embedding []float32) error
	GetByID(ctx context.Context, id uuid.UUID) (*GraphNode, error)
	ListByCompany(ctx context.Context, companyID uuid.UUID, entityType string) ([]*GraphNode, error)
	SearchSimilar(ctx context.Context, companyID uuid.UUID, embedding []float32, limit int, threshold float64) ([]*GraphNode, error)
	Update(ctx context.Context, node *GraphNode) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type Service interface {
	AddNode(ctx context.Context, companyID uuid.UUID, req *CreateNodeRequest) (*GraphNode, error)
	GetNode(ctx context.Context, companyID uuid.UUID, id uuid.UUID) (*GraphNode, error)
	ListNodes(ctx context.Context, companyID uuid.UUID, entityType string) ([]*GraphNode, error)
	Search(ctx context.Context, companyID uuid.UUID, req *SearchRequest) ([]*GraphNode, error)
	DeleteNode(ctx context.Context, companyID uuid.UUID, id uuid.UUID) error
}
