package auth

import (
	"aeo-backend/domain/user"
	"context"
)

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email" example:"john@example.com"`
	Password string `json:"password" binding:"required" example:"secret123"`
}

type RegisterRequest struct {
	user.CreateUserRequest
}

type AuthResponse struct {
	AccessToken  string     `json:"access_token"`
	RefreshToken string     `json:"refresh_token"`
	User         *user.User `json:"user"`
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type AuthService interface {
	Login(ctx context.Context, req *LoginRequest) (*AuthResponse, error)
	RegisterCompany(ctx context.Context, req *RegisterCompanyRequest) (*AuthResponse, error)
	Refresh(ctx context.Context, req *RefreshTokenRequest) (*TokenResponse, error)
	Logout(ctx context.Context, req *RefreshTokenRequest) error
	SendVerificationCode(ctx context.Context, email string) error
	VerifyEmail(ctx context.Context, req *VerifyEmailRequest) (*AuthResponse, error)
	ForgotPassword(ctx context.Context, req *ForgotPasswordRequest) error
	ResetPassword(ctx context.Context, req *ResetPasswordRequest) error
	AcceptInvite(ctx context.Context, req *AcceptInviteRequest) (*AuthResponse, error)
}
