package checkoutservice

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strconv"
	"strings"

	"e-commerce/internal/models"
	"e-commerce/internal/repository"
	"e-commerce/internal/service/chapservice"
)

type checkoutService struct {
	cartRepo     repository.CartRepository
	orderRepo    repository.OrderRepository
	productRepo  repository.ProductRepository
	chapService  chapservice.ChapService
	locationRepo repository.LocationRepository
	customerRepo repository.CustomerRepository
}

func NewCheckoutService(
	cartRepo repository.CartRepository,
	orderRepo repository.OrderRepository,
	productRepo repository.ProductRepository,
	chapService chapservice.ChapService,
	locationRepo repository.LocationRepository,
	customerRepo repository.CustomerRepository,
) CheckoutService {
	return &checkoutService{
		cartRepo:     cartRepo,
		orderRepo:    orderRepo,
		productRepo:  productRepo,
		chapService:  chapService,
		locationRepo: locationRepo,
		customerRepo: customerRepo,
	}
}

func (s *checkoutService) InitializePayment(ctx context.Context, userID int, req *models.ChapaInitializeRequest) (*models.ChapaInitializeResponse, error) {
	if strings.TrimSpace(req.Amount) == "" {
		return nil, errors.New("amount is required")
	}
	if strings.TrimSpace(req.Currency) == "" {
		return nil, errors.New("currency is required")
	}

	if strings.TrimSpace(req.TxRef) == "" {
		return nil, errors.New("transaction reference is required")
	}

	// Validate amount is a positive number
	amount, err := strconv.ParseFloat(req.Amount, 64)
	if err != nil || amount <= 0 {
		return nil, errors.New("amount must be a positive number")
	}

	// Validate email format
	if _, err := mail.ParseAddress(req.Email); err != nil {
		return nil, fmt.Errorf("invalid email format: %v", err)
	}

	return s.chapService.InitializePayment(req)
}

func (s *checkoutService) VerifyPayment(ctx context.Context, txRef string) error {
	// 1. Verify payment with Chapa
	verifyResp, err := s.chapService.VerifyPayment(txRef)
	if err != nil {
		return fmt.Errorf("failed to verify payment with chapa: %w", err)
	}

	order, err := s.orderRepo.FindByUUID(ctx, txRef)
	if err != nil {
		return fmt.Errorf("order not found for txRef %s: %w", txRef, err)
	}

	// 4. Update order as PAID (idempotent)
	err = s.orderRepo.UpdateStatus(ctx, order.ID, verifyResp.Status)
	if err != nil {
		return fmt.Errorf("failed to update order payment: %w", err)
	}

	return nil
}
