package userService

import (
	"context"
	"e-commerce/internal/models"
)

type UserService interface {
	GetUserProfile(ctx context.Context, userID int) (*models.User, error)
	UpdateUserProfile(ctx context.Context, user *models.User) error
	DeleteUser(ctx context.Context, userID int) error
}