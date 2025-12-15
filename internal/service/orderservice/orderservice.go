package orderservice

import (
	"context"
	"e-commerce/internal/models"
)

type OrderService interface {
	GetOrder(ctx context.Context, userID int, uuid string) (*models.Order, error)
	GetUserOrders(ctx context.Context, userID int, page, limit int) ([]*models.Order, error)
	UpdateOrderStatus(ctx context.Context, uuid, status, paymentStatus string) error
	GetOrderItems(ctx context.Context, orderUUID string) ([]*models.OrderItem, error)
}