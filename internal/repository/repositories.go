package repository

import (
	"context"
	"e-commerce/internal/models"
)

type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	FindByID(ctx context.Context, id int) (*models.User, error)
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	FindByUUID(ctx context.Context, uuid string) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
	Delete(ctx context.Context, id int) error
}

type ProductRepository interface {
	Create(ctx context.Context, product *models.Product) error
	FindByID(ctx context.Context, id int) (*models.Product, error)
	FindByUUID(ctx context.Context, uuid string) (*models.Product, error)
	FindAll(ctx context.Context, page, limit int) ([]*models.Product, error)
	Update(ctx context.Context, product *models.Product) error
	Delete(ctx context.Context, id int) error
	UpdateStock(ctx context.Context, productID, quantity int) error
}

type CartRepository interface {
	AddItem(ctx context.Context, cart *models.Cart) error
	GetUserCart(ctx context.Context, userID int) ([]*models.Cart, error)
	UpdateItem(ctx context.Context, cart *models.Cart) error
	RemoveItem(ctx context.Context, userID, productID int) error
	ClearCart(ctx context.Context, userID int) error
	GetCartItem(ctx context.Context, userID, productID int) (*models.Cart, error)
}

type OrderRepository interface {
	Create(ctx context.Context, order *models.Order) error
	FindByID(ctx context.Context, id int) (*models.Order, error)
	FindByUUID(ctx context.Context, uuid string) (*models.Order, error)
	FindByUserID(ctx context.Context, userID int, page, limit int) ([]*models.Order, error)
	UpdateStatus(ctx context.Context, orderID int, status, paymentStatus string) error
	UpdatePaymentInfo(ctx context.Context, orderID int, chapTransactionID, chapPaymentURL string) error

	// Order Items
	CreateOrderItem(ctx context.Context, item *models.OrderItem) error
	GetOrderItems(ctx context.Context, orderID int) ([]*models.OrderItem, error)
}

type PaymentRepository interface {
	CreateTransaction(ctx context.Context, transaction *models.PaymentTransaction) error
	FindTransactionByID(ctx context.Context, id int) (*models.PaymentTransaction, error)
	FindTransactionByTransactionID(ctx context.Context, transactionID string) (*models.PaymentTransaction, error)
	UpdateTransactionStatus(ctx context.Context, transactionID, status string, metadata string) error
}
