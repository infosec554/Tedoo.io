package token

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"aeo-backend/domain/user"
)

type UserClaims struct {
	UserID    string `json:"user_id"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	CompanyID string `json:"company_id"`
	jwt.RegisteredClaims
}

type JWTManager struct {
	SecretKey []byte
}

func NewJWTManager(secret string) *JWTManager {
	return &JWTManager{SecretKey: []byte(secret)}
}

// GenerateUserAccessToken generates access token for regular users
func (j *JWTManager) GenerateUserAccessToken(u *user.User) (string, int64, error) {
	exp := time.Now().Add(15 * time.Minute) // 15 minutes validity

	claims := UserClaims{
		UserID:    u.ID,
		Email:     u.Email,
		Role:      u.Role,
		CompanyID: u.CompanyID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(exp),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(j.SecretKey)
	if err != nil {
		return "", 0, err
	}
	return signed, int64(time.Until(exp).Seconds()), nil
}

// GenerateUserRefreshToken generates refresh token for regular users
func (j *JWTManager) GenerateUserRefreshToken(u *user.User) (string, error) {
	exp := time.Now().Add(7 * 24 * time.Hour) // 7 days validity

	claims := UserClaims{
		UserID: u.ID,
		Email:  u.Email,
		// Role and CompanyID are less critical for refresh token but good to have consistency if needed
		// For refresh token, we mostly need UserID. But using same struct is fine.
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(exp),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(j.SecretKey)
}

func (j *JWTManager) Verify(tokenStr string) (*UserClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &UserClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return j.SecretKey, nil
	})
	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*UserClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, fmt.Errorf("invalid token")
}
