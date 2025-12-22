package orderservice

import (
	"context"
	"e-commerce/internal/models"
)

type OrderService interface {
	GetOrder(ctx context.Context, userID int, uuid string) (*models.Order, error)
	GetUserOrders(ctx context.Context, userID int, page, limit int) ([]*models.Order, error)
	GetAllOrders(ctx context.Context, page, limit int) ([]*models.Order, error)
	UpdateOrderStatus(ctx context.Context, uuid, paymentStatus string) error
	DeleteOrder(ctx context.Context, orderUUID string) error
}