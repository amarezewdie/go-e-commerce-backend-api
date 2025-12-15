package checkoutservice

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"e-commerce/internal/models"
	"e-commerce/internal/repository"
	"e-commerce/internal/service/chapservice"

	"github.com/rs/zerolog/log"
)

type checkoutService struct {
	cartRepo      repository.CartRepository
	orderRepo     repository.OrderRepository
	productRepo   repository.ProductRepository
	paymentRepo   repository.PaymentRepository
	chapService   chapservice.ChapService
	appBaseURL    string
	appWebhookURL string
	clientBaseURL string
}

func NewCheckoutService(
	cartRepo repository.CartRepository,
	orderRepo repository.OrderRepository,
	productRepo repository.ProductRepository,
	paymentRepo repository.PaymentRepository,
	chapService chapservice.ChapService,
	appBaseURL string,
	appWebhookURL string,
	clientBaseURL string,
) CheckoutService {
	return &checkoutService{
		cartRepo:      cartRepo,
		orderRepo:     orderRepo,
		productRepo:   productRepo,
		paymentRepo:   paymentRepo,
		chapService:   chapService,
		appBaseURL:    appBaseURL,
		appWebhookURL: appWebhookURL,
		clientBaseURL: clientBaseURL,
	}
}

// CreateOrder creates a new order from cart
func (s *checkoutService) CreateOrder(ctx context.Context, userID int, shippingAddress, paymentMethod string) (*models.Order, error) {
	// Get cart items
	cartItems, err := s.cartRepo.GetUserCart(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cart: %v", err)
	}

	if len(cartItems) == 0 {
		return nil, fmt.Errorf("cart is empty")
	}

	// Calculate total and validate stock
	var totalAmount float64
	for _, item := range cartItems {
		totalAmount += item.TotalPrice

		product, err := s.productRepo.FindByID(ctx, item.ProductID)
		if err != nil {
			return nil, fmt.Errorf("failed to check product stock: %v", err)
		}
		if product.StockQuantity < item.Quantity {
			return nil, fmt.Errorf("insufficient stock for product: %s (available: %d, requested: %d)",
				product.Name, product.StockQuantity, item.Quantity)
		}
	}

	// Create order with transaction
	db := s.orderRepo.(interface{ GetDB() *sql.DB }).GetDB()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		} else if err != nil {
			tx.Rollback()
		}
	}()

	// Create order
	order := &models.Order{
		UUID:            models.GenerateUUID(),
		UserID:          userID,
		TotalAmount:     totalAmount,
		Status:          "pending",
		ShippingAddress: shippingAddress,
		PaymentMethod:   paymentMethod,
		PaymentStatus:   "pending",
	}

	orderQuery := `INSERT INTO orders (uuid, user_id, total_amount, status, shipping_address, payment_method, payment_status) 
                   VALUES (?, ?, ?, ?, ?, ?, ?)`
	result, err := tx.ExecContext(ctx, orderQuery,
		order.UUID,
		order.UserID,
		order.TotalAmount,
		order.Status,
		order.ShippingAddress,
		order.PaymentMethod,
		order.PaymentStatus,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create order: %v", err)
	}

	orderID, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("failed to get order ID: %v", err)
	}
	order.ID = int(orderID)

	// Create order items and update stock
	for _, item := range cartItems {
		orderItemQuery := `INSERT INTO order_items (order_id, product_id, quantity, price, subtotal) 
                          VALUES (?, ?, ?, ?, ?)`
		_, err := tx.ExecContext(ctx, orderItemQuery,
			order.ID,
			item.ProductID,
			item.Quantity,
			item.ProductPrice,
			item.TotalPrice,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create order item: %v", err)
		}

		updateStockQuery := `UPDATE products SET stock_quantity = stock_quantity - ? WHERE id = ?`
		_, err = tx.ExecContext(ctx, updateStockQuery, item.Quantity, item.ProductID)
		if err != nil {
			return nil, fmt.Errorf("failed to update product stock: %v", err)
		}
	}

	// Clear cart
	clearCartQuery := `DELETE FROM carts WHERE user_id = ?`
	_, err = tx.ExecContext(ctx, clearCartQuery, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to clear cart: %v", err)
	}

	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %v", err)
	}

	return order, nil
}

// ProcessPayment initiates payment with Chap gateway
func (s *checkoutService) ProcessPayment(ctx context.Context, order *models.Order, customerEmail, customerName string) (*models.ChapPaymentResponse, error) {
	// Build URLs for different payment outcomes
	successURL := fmt.Sprintf("%s/checkout/success?order_id=%s", s.clientBaseURL, order.UUID)
	failureURL := fmt.Sprintf("%s/checkout/failed?order_id=%s", s.clientBaseURL, order.UUID)
	cancelURL := fmt.Sprintf("%s/checkout/cancelled?order_id=%s", s.clientBaseURL, order.UUID)

	// Return URL that Chap will redirect to after payment
	returnURL := fmt.Sprintf("%s/api/payments/callback?order_id=%s", s.appBaseURL, order.UUID)

	// Create payment request with all URLs
	paymentReq := &models.ChapPaymentRequest{
		Amount:        order.TotalAmount,
		Currency:      "ETB", // Changed from USD to ETB
		OrderID:       order.UUID,
		CustomerEmail: customerEmail,
		CustomerName:  customerName,
		ReturnURL:     returnURL,
		WebhookURL:    s.appWebhookURL,
	}

	// Call Chap service
	paymentResp, err := s.chapService.CreatePayment(paymentReq)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create payment with Chap")
		return nil, fmt.Errorf("failed to create payment: %v", err)
	}

	if !paymentResp.Success {
		log.Error().Str("error", paymentResp.Error).Msg("Chap payment creation failed")
		return paymentResp, nil
	}

	// Store URLs in order metadata for later redirect
	urlsJSON, _ := json.Marshal(map[string]string{
		"success_url": successURL,
		"failure_url": failureURL,
		"cancel_url":  cancelURL,
	})

	// Update order with payment info and URLs
	if err := s.orderRepo.UpdatePaymentInfo(ctx, order.ID, paymentResp.TransactionID, paymentResp.PaymentURL); err != nil {
		log.Error().Err(err).Msg("Failed to update order with payment info")
	}

	// Create payment transaction with URLs in metadata
	transaction := &models.PaymentTransaction{
		UUID:           models.GenerateUUID(),
		OrderID:        order.ID,
		TransactionID:  paymentResp.TransactionID,
		Amount:         order.TotalAmount,
		Currency:       "ETB",
		Status:         "pending",
		PaymentGateway: "chap",
		Metadata:       string(urlsJSON),
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := s.paymentRepo.CreateTransaction(ctx, transaction); err != nil {
		log.Error().Err(err).Msg("Failed to create payment transaction record")
	}

	log.Info().
		Str("order_id", order.UUID).
		Str("transaction_id", paymentResp.TransactionID).
		Float64("amount", order.TotalAmount).
		Msg("Payment initiated with Chap")

	return paymentResp, nil
}

// HandleCallback processes Chap redirect after payment
func (s *checkoutService) HandleCallback(ctx context.Context, orderUUID, transactionID, status string) (string, error) {
	// Get order
	order, err := s.orderRepo.FindByUUID(ctx, orderUUID)
	if err != nil {
		return "", fmt.Errorf("order not found: %v", err)
	}

	// Find payment transaction
	transaction, err := s.paymentRepo.FindTransactionByTransactionID(ctx, transactionID)
	if err != nil {
		log.Error().Err(err).Msg("Payment transaction not found")
	}

	// Update transaction status if found
	if transaction != nil {
		metadata := fmt.Sprintf(`{"callback_status": "%s", "updated_at": "%s"}`,
			status, time.Now().Format(time.RFC3339))
		if err := s.paymentRepo.UpdateTransactionStatus(ctx, transactionID, status, metadata); err != nil {
			log.Error().Err(err).Msg("Failed to update transaction status")
		}
	}

	// Parse URLs from metadata
	var urls struct {
		SuccessURL string `json:"success_url"`
		FailureURL string `json:"failure_url"`
		CancelURL  string `json:"cancel_url"`
	}

	if transaction != nil && transaction.Metadata != "" {
		if err := json.Unmarshal([]byte(transaction.Metadata), &urls); err != nil {
			log.Error().Err(err).Msg("Failed to parse URLs from metadata")
		}
	}

	// Default URLs if not found in metadata
	if urls.SuccessURL == "" {
		urls.SuccessURL = fmt.Sprintf("%s/checkout/success?order_id=%s", s.clientBaseURL, order.UUID)
	}
	if urls.FailureURL == "" {
		urls.FailureURL = fmt.Sprintf("%s/checkout/failed?order_id=%s", s.clientBaseURL, order.UUID)
	}
	if urls.CancelURL == "" {
		urls.CancelURL = fmt.Sprintf("%s/checkout/cancelled?order_id=%s", s.clientBaseURL, order.UUID)
	}

	// Determine redirect URL based on status
	var redirectURL string
	switch strings.ToLower(status) {
	case "success", "completed", "paid":
		// Update order status
		if err := s.orderRepo.UpdateStatus(ctx, order.ID, "processing", "paid"); err != nil {
			log.Error().Err(err).Msg("Failed to update order status to paid")
		}
		redirectURL = urls.SuccessURL

	case "failed", "declined", "error":
		// Update order status
		if err := s.orderRepo.UpdateStatus(ctx, order.ID, "pending", "failed"); err != nil {
			log.Error().Err(err).Msg("Failed to update order status to failed")
		}
		redirectURL = urls.FailureURL

	case "cancelled", "canceled":
		// Update order status
		if err := s.orderRepo.UpdateStatus(ctx, order.ID, "cancelled", "cancelled"); err != nil {
			log.Error().Err(err).Msg("Failed to update order status to cancelled")
		}
		redirectURL = urls.CancelURL

	case "pending":
		// Still processing, redirect to pending page
		pendingURL := fmt.Sprintf("%s/checkout/pending?order_id=%s", s.clientBaseURL, order.UUID)
		redirectURL = pendingURL

	default:
		// Unknown status, redirect to error page
		errorURL := fmt.Sprintf("%s/checkout/error?order_id=%s&status=%s", s.clientBaseURL, order.UUID, status)
		redirectURL = errorURL
	}

	log.Info().
		Str("order_id", order.UUID).
		Str("status", status).
		Str("redirect_url", redirectURL).
		Msg("Processing payment callback")

	return redirectURL, nil
}

// HandleWebhook processes Chap async webhooks
func (s *checkoutService) HandleWebhook(ctx context.Context, payload []byte, signature string) error {
	if !s.chapService.VerifyWebhookSignature(payload, signature) {
		return fmt.Errorf("invalid webhook signature")
	}

	var webhook struct {
		Event string `json:"event"`
		Data  struct {
			ID       string `json:"id"`
			Status   string `json:"status"`
			OrderID  string `json:"order_id"`
			Amount   int64  `json:"amount"`
			Currency string `json:"currency"`
		} `json:"data"`
	}

	if err := json.Unmarshal(payload, &webhook); err != nil {
		return fmt.Errorf("failed to parse webhook payload: %v", err)
	}

	log.Info().
		Str("event", webhook.Event).
		Str("transaction_id", webhook.Data.ID).
		Str("order_id", webhook.Data.OrderID).
		Msg("Received Chap webhook")

	// Find the order
	order, err := s.orderRepo.FindByUUID(ctx, webhook.Data.OrderID)
	if err != nil {
		return fmt.Errorf("order not found: %v", err)
	}

	// Update payment transaction
	metadata, _ := json.Marshal(webhook)
	if err := s.paymentRepo.UpdateTransactionStatus(ctx, webhook.Data.ID, webhook.Data.Status, string(metadata)); err != nil {
		log.Error().Err(err).Msg("Failed to update payment transaction")
	}

	// Map webhook event to order/payment status
	var paymentStatus, orderStatus string
	switch webhook.Event {
	case "payment.succeeded":
		paymentStatus = "paid"
		orderStatus = "processing"
	case "payment.failed":
		paymentStatus = "failed"
		orderStatus = "pending"
	case "payment.refunded":
		paymentStatus = "refunded"
		orderStatus = "cancelled"
	case "payment.pending":
		paymentStatus = "pending"
		orderStatus = "pending"
	case "payment.cancelled":
		paymentStatus = "cancelled"
		orderStatus = "cancelled"
	default:
		log.Info().Str("event", webhook.Event).Msg("Unhandled webhook event")
		return nil
	}

	// Update order status
	if err := s.orderRepo.UpdateStatus(ctx, order.ID, orderStatus, paymentStatus); err != nil {
		return fmt.Errorf("failed to update order status: %v", err)
	}

	log.Info().
		Str("order_id", order.UUID).
		Str("payment_status", paymentStatus).
		Str("order_status", orderStatus).
		Msg("Order status updated via webhook")

	return nil
}

func (s *checkoutService) GetPaymentStatus(ctx context.Context, transactionID string) (string, error) {
	return s.chapService.CheckPaymentStatus(transactionID)
}

// GetOrderByUUID retrieves order by UUID
func (s *checkoutService) GetOrderByUUID(ctx context.Context, orderUUID string) (*models.Order, error) {
	return s.orderRepo.FindByUUID(ctx, orderUUID)
}
