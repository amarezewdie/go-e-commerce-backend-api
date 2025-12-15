package cartservice

import (
	"context"
	"e-commerce/internal/models"
)

type CartService interface {
	AddToCart(ctx context.Context, userID int, productUUID string, quantity int) error
	GetCart(ctx context.Context, userID int) ([]*models.Cart, error)
	UpdateCartItem(ctx context.Context, userID int, productUUID string, quantity int) error
	RemoveFromCart(ctx context.Context, userID int, productUUID string) error
	ClearCart(ctx context.Context, userID int) error
}
