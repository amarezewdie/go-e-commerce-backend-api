package productservice

import (
	"context"
	"e-commerce/internal/models"
	"e-commerce/internal/repository"
)

type productService struct {
	productRepo repository.ProductRepository
}

func NewProductService(productRepo repository.ProductRepository) Productservice {
	return &productService{productRepo: productRepo}
}
func (s *productService) CreateProduct(ctx context.Context, product *models.Product) error {
	product.UUID = models.GenerateUUID()
	return s.productRepo.Create(ctx, product)
}

func (s *productService) GetProduct(ctx context.Context, uuid string) (*models.Product, error) {
	return s.productRepo.FindByUUID(ctx, uuid)
}

func (s *productService) GetALLProducts(ctx context.Context, page, limit int) ([]*models.Product, error) {
	return s.productRepo.FindAll(ctx, page, limit)
}

func (s *productService) UpdateProduct(ctx context.Context, product *models.Product) error {
	return s.productRepo.Update(ctx, product)
}

func (s *productService) DeleteProduct(ctx context.Context, uuid string) error {
	product, err := s.productRepo.FindByUUID(ctx, uuid)
	if err != nil {
		return err
	}

	return s.productRepo.Delete(ctx, product.ID)
}

func (s *productService) UpdateStock(ctx context.Context, uuid string, quantity int) error {
	product, err := s.productRepo.FindByUUID(ctx, uuid)
	if err != nil {
		return err
	}

	return s.productRepo.UpdateStock(ctx, product.ID, quantity)
}
