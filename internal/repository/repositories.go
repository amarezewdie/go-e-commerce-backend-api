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
	FindAllOrders(ctx context.Context, page, limit int) ([]*models.Order, error) // New method
	UpdateStatus(ctx context.Context, orderID int, paymentStatus string) error
	Delete(ctx context.Context, orderID int) error // New method
	FindOrderItemsByOrderID(ctx context.Context, orderID int) ([]models.OrderItem, error)

	// Order Items - These are now handled within the Order struct directly
}

type LocationRepository interface {
	Create(ctx context.Context, location *models.Location) (int, error)
	FindByDetails(ctx context.Context, town, country, region, kebele, woreda string) (*models.Location, error)
}

type CustomerRepository interface {
	Create(ctx context.Context, customer *models.Customer) error
	FindByAccountID(ctx context.Context, accountID int) (*models.Customer, error)
	Update(ctx context.Context, customer *models.Customer) error
}

type NotificationRepository interface {
	Create(ctx context.Context, notification *models.Notification) error
	FindByUserID(ctx context.Context, userID int, page, limit int) ([]*models.Notification, error)
	MarkAsRead(ctx context.Context, notificationID int) error
}
