package authservice

import (
	"context"
	"e-commerce/internal/models"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID int `json:"user_id"`
	jwt.RegisteredClaims
}

type Authservice interface {
	RegisterUser(ctx context.Context, user *models.User) (string, error)
	LoginUser(ctx context.Context, email, password string) (string, error)
	VerifyToken(tokenString string) (*Claims, error)
}
