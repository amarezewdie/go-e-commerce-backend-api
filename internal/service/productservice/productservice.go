package productservice

import (
	"context"
	"e-commerce/internal/models"
)

type Productservice interface {
	CreateProduct(ctx context.Context, product *models.Product) error
	GetProduct(ctx context.Context, uuid string) (*models.Product, error)
	GetALLProducts(ctx context.Context, page, limit int) ([]*models.Product, error)
	UpdateProduct(ctx context.Context, product *models.Product) error
	DeleteProduct(ctx context.Context, uuid string) error
	UpdateStock(ctx context.Context, uuid string, quantity int) error
}
