package checkoutservice

import (
	"context"
	"e-commerce/internal/models"
)

type CheckoutService interface {
	CreateOrder(ctx context.Context, userID int, shippingAddress, paymentMethod string) (*models.Order, error)
	ProcessPayment(ctx context.Context, order *models.Order, customerEmail, customerName string) (*models.ChapPaymentResponse, error)
	HandleCallback(ctx context.Context, orderUUID, transactionID, status string) (string, error)
	HandleWebhook(ctx context.Context, payload []byte, signature string) error
	GetPaymentStatus(ctx context.Context, transactionID string) (string, error)
	GetOrderByUUID(ctx context.Context, orderUUID string) (*models.Order, error)
}
