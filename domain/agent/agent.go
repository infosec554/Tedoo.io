package agent

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Agent struct {
	ID           uuid.UUID       `json:"id" db:"id"`
	Slug         string          `json:"slug" db:"slug"`
	Name         string          `json:"name" db:"name"`
	Description  string          `json:"description" db:"description"`
	AgentType    string          `json:"agent_type" db:"agent_type"`
	FunctionSlug *string         `json:"function_slug,omitempty" db:"function_slug"`
	Status       string          `json:"status" db:"status"`
	Config       json.RawMessage `json:"config" db:"config"`
	RequiredPlan string          `json:"required_plan" db:"required_plan"`
	IsActive     bool            `json:"is_active" db:"is_active"`
	CreatedAt    time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at" db:"updated_at"`
}

type AgentRun struct {
	ID          uuid.UUID       `json:"id" db:"id"`
	AgentID     uuid.UUID       `json:"agent_id" db:"agent_id"`
	CompanyID   uuid.UUID       `json:"company_id" db:"company_id"`
	UserID      *uuid.UUID      `json:"user_id,omitempty" db:"user_id"`
	Status      string          `json:"status" db:"status"`
	Input       json.RawMessage `json:"input" db:"input"`
	Output      json.RawMessage `json:"output,omitempty" db:"output"`
	ErrorMsg    *string         `json:"error_msg,omitempty" db:"error_msg"`
	StartedAt   *time.Time      `json:"started_at,omitempty" db:"started_at"`
	CompletedAt *time.Time      `json:"completed_at,omitempty" db:"completed_at"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
}

type StartAgentRequest struct {
	AgentSlug string          `json:"agent_slug" binding:"required"`
	Input     json.RawMessage `json:"input"`
}

type ListRunsRequest struct {
	AgentSlug string `form:"agent_slug"`
	Status    string `form:"status"`
	Page      int    `form:"page,default=1"`
	Limit     int    `form:"limit,default=20"`
}

type Repository interface {
	List(ctx context.Context) ([]*Agent, error)
	GetBySlug(ctx context.Context, slug string) (*Agent, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status string) error

	CreateRun(ctx context.Context, run *AgentRun) error
	GetRunByID(ctx context.Context, id uuid.UUID) (*AgentRun, error)
	UpdateRun(ctx context.Context, run *AgentRun) error
	ListRuns(ctx context.Context, companyID uuid.UUID, req *ListRunsRequest) ([]*AgentRun, error)
}

type Service interface {
	List(ctx context.Context) ([]*Agent, error)
	GetBySlug(ctx context.Context, slug string) (*Agent, error)
	Start(ctx context.Context, companyID uuid.UUID, userID uuid.UUID, req *StartAgentRequest) (*AgentRun, error)
	Stop(ctx context.Context, companyID uuid.UUID, runID uuid.UUID) error
	ListRuns(ctx context.Context, companyID uuid.UUID, req *ListRunsRequest) ([]*AgentRun, error)
	GetRun(ctx context.Context, companyID uuid.UUID, runID uuid.UUID) (*AgentRun, error)
}
