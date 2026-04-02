package auth

import "time"

type RefreshToken struct {
	ID        string    `json:"id" example:"123e4567-e89b-12d3-a456-426614174000"`
	UserID    string    `json:"user_id" example:"123e4567-e89b-12d3-a456-426614174000"`
	TokenHash string    `json:"token_hash"`
	ExpiresAt time.Time `json:"expires_at" example:"2023-01-01T00:00:00Z"`
	CreatedAt time.Time `json:"created_at" example:"2023-01-01T00:00:00Z"`
}
