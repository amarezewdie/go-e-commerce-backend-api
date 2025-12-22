package orderservice

import (
	"context"
	"e-commerce/internal/models"
	"e-commerce/internal/repository"
	"e-commerce/internal/service/notificationservice"
	"fmt"
)

type orderService struct {
	orderRepo           repository.OrderRepository
	productRepo         repository.ProductRepository // Needed for order item product details
	notificationService notificationservice.NotificationService
}

func NewOrderService(orderRepo repository.OrderRepository, productRepo repository.ProductRepository, notificationService notificationservice.NotificationService) OrderService {
	return &orderService{
		orderRepo:           orderRepo,
		productRepo:         productRepo,
		notificationService: notificationService,
	}
}

func (s *orderService) GetOrder(ctx context.Context, userID int, uuid string) (*models.Order, error) {
	order, err := s.orderRepo.FindByUUID(ctx, uuid)
	if err != nil {
		return nil, fmt.Errorf("failed to find order by UUID: %w", err)
	}
	if order == nil {
		return nil, nil // Not found
	}
	if order.UserID != userID {
		return nil, models.ErrUnauthorized
	}

	// Enrich order items with product details
	if err := s.enrichOrderItems(ctx, order.Items); err != nil {
		return nil, fmt.Errorf("failed to enrich order items for order %s: %w", uuid, err)
	}

	return order, nil
}

func (s *orderService) GetUserOrders(ctx context.Context, userID int, page, limit int) ([]*models.Order, error) {
	orders, err := s.orderRepo.FindByUserID(ctx, userID, page, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to find orders by user ID: %w", err)
	}

	for _, order := range orders {
		if err := s.enrichOrderItems(ctx, order.Items); err != nil {
			return nil, fmt.Errorf("failed to enrich order items for order %s: %w", order.UUID, err)
		}
	}
	return orders, nil
}

func (s *orderService) GetAllOrders(ctx context.Context, page, limit int) ([]*models.Order, error) {
	orders, err := s.orderRepo.FindAllOrders(ctx, page, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to find all orders: %w", err)
	}

	for _, order := range orders {
		if err := s.enrichOrderItems(ctx, order.Items); err != nil {
			return nil, fmt.Errorf("failed to enrich order items for order %s: %w", order.UUID, err)
		}
	}
	return orders, nil
}

func (s *orderService) UpdateOrderStatus(ctx context.Context, uuid, paymentStatus string) error {
	order, err := s.orderRepo.FindByUUID(ctx, uuid)
	if err != nil {
		return fmt.Errorf("failed to find order by UUID: %w", err)
	}
	if order == nil {
		return fmt.Errorf("order with UUID %s not found", uuid)
	}

	// Send notification for status update
	notificationMetadata := map[string]interface{}{
		"orderID":       order.ID,
		"orderUUID":     order.UUID,
		"oldStatus":     order.Status,
		"paymentStatus": paymentStatus,
	}
	notificationMessage := fmt.Sprintf("Your order #%s status has been updated to %s.", order.UUID, paymentStatus)
	if err := s.notificationService.CreateNotification(ctx, order.UserID, "ORDER_STATUS_UPDATE", notificationMessage, notificationMetadata); err != nil {
		// Log the error but don't block the order status update
		fmt.Printf("Failed to create notification for order %s: %v\n", order.UUID, err)
	}

	return s.orderRepo.UpdateStatus(ctx, order.ID, paymentStatus)
}

func (s *orderService) DeleteOrder(ctx context.Context, orderUUID string) error {
	order, err := s.orderRepo.FindByUUID(ctx, orderUUID)
	if err != nil {
		return fmt.Errorf("failed to find order by UUID: %w", err)
	}
	if order == nil {
		return fmt.Errorf("order with UUID %s not found", orderUUID)
	}

	// Add business rules for deletion if any (e.g., cannot delete shipped orders)
	if order.Status == "shipped" || order.Status == "delivered" {
		return fmt.Errorf("cannot delete order with status %s", order.Status)
	}

	// Send notification for order deletion
	notificationMetadata := map[string]interface{}{
		"orderID":     order.ID,
		"orderUUID":   order.UUID,
		"totalAmount": order.TotalAmount,
	}
	notificationMessage := fmt.Sprintf("Your order #%s has been cancelled.", order.UUID)
	if err := s.notificationService.CreateNotification(ctx, order.UserID, "ORDER_DELETED", notificationMessage, notificationMetadata); err != nil {
		fmt.Printf("Failed to create notification for deleted order %s: %v\n", order.UUID, err)
	}

	return s.orderRepo.Delete(ctx, order.ID)
}

// Helper function to enrich order items with product names

func (s *orderService) enrichOrderItems(ctx context.Context, items []models.OrderItem) error {

	for i := range items {

		product, err := s.productRepo.FindByID(ctx, items[i].ProductID)

		if err != nil {

			return fmt.Errorf("failed to find product for order item %d: %w", items[i].ID, err)

		}

		items[i].ProductName = product.Name

	}

	return nil

}
