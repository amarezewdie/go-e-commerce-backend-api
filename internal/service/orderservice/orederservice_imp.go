package orderservice

import (
	"context"
	"e-commerce/internal/models"
	"e-commerce/internal/repository"
)

type orderService struct {
	orderRepo   repository.OrderRepository
	productRepo repository.ProductRepository
}

func NewOrderService(orderRepo repository.OrderRepository, productRepo repository.ProductRepository) OrderService {
	return &orderService{
		orderRepo:   orderRepo,
		productRepo: productRepo,
	}
}

func (s *orderService) GetOrder(ctx context.Context, userID int, uuid string) (*models.Order, error) {
	order, err := s.orderRepo.FindByUUID(ctx, uuid)
	if err != nil {
		return nil, err
	}
	if order.UserID != userID {
		return nil, models.ErrUnauthorized
	}
	return order, nil
}

func (s *orderService) GetUserOrders(ctx context.Context, userID int, page, limit int) ([]*models.Order, error) {
	return s.orderRepo.FindByUserID(ctx, userID, page, limit)
}

func (s *orderService) UpdateOrderStatus(ctx context.Context, uuid, status, paymentStatus string) error {
	order, err := s.orderRepo.FindByUUID(ctx, uuid)
	if err != nil {
		return err
	}

	return s.orderRepo.UpdateStatus(ctx, order.ID, status, paymentStatus)
}

func (s *orderService) GetOrderItems(ctx context.Context, orderUUID string) ([]*models.OrderItem, error) {
	order, err := s.orderRepo.FindByUUID(ctx, orderUUID)
	if err != nil {
		return nil, err
	}

	items, err := s.orderRepo.GetOrderItems(ctx, order.ID)
	if err != nil {
		return nil, err
	}

	for _, item := range items {
		product, err := s.productRepo.FindByID(ctx, item.ProductID)
		if err != nil {
			return nil, err
		}
		item.ProductName = product.Name
	}
	return items, nil
}