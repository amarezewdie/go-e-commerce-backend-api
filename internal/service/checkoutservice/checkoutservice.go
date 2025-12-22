package checkoutservice

import (
	"context"
	"e-commerce/internal/models"
)

// CheckoutService defines the interface for the checkout process.
type CheckoutService interface {
	InitializePayment(ctx context.Context, userID int, req *models.ChapaInitializeRequest) (*models.ChapaInitializeResponse, error)
	VerifyPayment(ctx context.Context, txRef string) error
}
