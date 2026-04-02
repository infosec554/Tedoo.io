package user

import (
	"context"
	"time"
)

type User struct {
	ID           string    `json:"id" example:"123e4567-e89b-12d3-a456-426614174000"`
	CompanyID    string    `json:"company_id" example:"123e4567-e89b-12d3-a456-426614174000"`
	Email        string    `json:"email" example:"john@example.com"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role" example:"company_owner"`
	IsActive     bool      `json:"is_active" example:"true"`
	CreatedAt    time.Time `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt    time.Time `json:"updated_at" example:"2023-01-01T00:00:00Z"`
}

type CreateUserRequest struct {
	CompanyID string `json:"company_id" binding:"required" example:"123e4567-e89b-12d3-a456-426614174000"`
	Email     string `json:"email" binding:"required,email" example:"john@example.com"`
	Password  string `json:"password" binding:"required" example:"secret123"`
	Role      string `json:"role" binding:"required,oneof=super_admin company_owner company_manager analyst" example:"company_owner"`
}

// UserRepository defines the interface for user data operations.
type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByID(ctx context.Context, id string) (*User, error)
	GetByIDAndCompany(ctx context.Context, id string, companyID string) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	ListByCompany(ctx context.Context, companyID string) ([]*User, error)
	Update(ctx context.Context, user *User) error
	UpdatePassword(ctx context.Context, user *User) error
	UpdateEmail(ctx context.Context, id string, email string) error
}

type UserResponse struct {
	ID        string    `json:"id"`
	CompanyID string    `json:"company_id"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

type InviteUserRequest struct {
	Email string `json:"email" binding:"required,email" example:"employee@example.com"`
	Role  string `json:"role" binding:"required,oneof=company_manager analyst" example:"analyst"`
}

type UpdateUserRoleRequest struct {
	Role string `json:"role" binding:"required,oneof=company_manager analyst" example:"company_manager"`
}

type UpdateUserRequest struct {
	Email    string `json:"email" example:"john@example.com"`
	Password string `json:"password" example:"secret123"`
	Role     string `json:"role" example:"company_owner"`
	IsActive *bool  `json:"is_active" example:"true"`
}

type UpdateProfileRequest struct {
	Email string `json:"email" binding:"omitempty,email" example:"new@example.com"`
}

type ChangePasswordRequest struct {
	OldPassword     string `json:"old_password" binding:"required" example:"secret123"`
	NewPassword     string `json:"new_password" binding:"required,min=6" example:"newsecret123"`
	ConfirmPassword string `json:"confirm_password" binding:"required,eqfield=NewPassword" example:"newsecret123"`
}
