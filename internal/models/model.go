package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var ErrUnauthorized = errors.New("unauthorized")

type User struct {
	ID           int       `json:"id"`
	UUID         string    `json:"uuid"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	Phone        string    `json:"phone,omitempty"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"`
	IsVerified   bool      `json:"is_verified"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Product struct {
	ID            int       `json:"id"`
	UUID          string    `json:"uuid"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	Price         float64   `json:"price"`
	StockQuantity int       `json:"stock_quantity"`
	Category      string    `json:"category"`
	ImageURL      string    `json:"image_url,omitempty"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Cart struct {
	ID        int       `json:"id"`
	UUID      string    `json:"uuid"`
	UserID    int       `json:"user_id"`
	ProductID int       `json:"product_id"`
	Quantity  int       `json:"quantity"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Joined fields
	ProductName  string   `json:"product_name,omitempty"`
	ProductPrice float64  `json:"product_price,omitempty"`
	TotalPrice   float64  `json:"total_price,omitempty"`
	Product      *Product `json:"product,omitempty"`
}

type Order struct {
	ID                int       `json:"id"`
	UUID              string    `json:"uuid"`
	UserID            int       `json:"user_id"`
	TotalAmount       float64   `json:"total_amount"`
	Status            string    `json:"status"`
	ShippingAddress   string    `json:"shipping_address"`
	PaymentMethod     string    `json:"payment_method"`
	PaymentStatus     string    `json:"payment_status"`
	ChapTransactionID string    `json:"chap_transaction_id,omitempty"`
	ChapPaymentURL    string    `json:"chap_payment_url,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type OrderItem struct {
	ID        int     `json:"id"`
	OrderID   int     `json:"order_id"`
	ProductID int     `json:"product_id"`
	Quantity  int     `json:"quantity"`
	Price     float64 `json:"price"`
	Subtotal  float64 `json:"subtotal"`

	// Joined fields
	ProductName string `json:"product_name,omitempty"`
}

type PaymentTransaction struct {
	ID             int       `json:"id"`
	UUID           string    `json:"uuid"`
	OrderID        int       `json:"order_id"`
	TransactionID  string    `json:"transaction_id"`
	Amount         float64   `json:"amount"`
	Currency       string    `json:"currency"`
	Status         string    `json:"status"`
	PaymentGateway string    `json:"payment_gateway"`
	Metadata       string    `json:"metadata,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type ChapPaymentRequest struct {
	Amount        float64                `json:"amount"`
	Currency      string                 `json:"currency"`
	OrderID       string                 `json:"order_id"`
	CustomerEmail string                 `json:"customer_email"`
	CustomerName  string                 `json:"customer_name"`
	ReturnURL     string                 `json:"return_url"`
	WebhookURL    string                 `json:"webhook_url"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
}

type ChapPaymentResponse struct {
	Success       bool   `json:"success"`
	PaymentURL    string `json:"payment_url"`
	TransactionID string `json:"transaction_id"`
	Error         string `json:"error,omitempty"`
}

type AuthRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

func GenerateUUID() string {
	return uuid.New().String()
}

type CreatePaymentRequest struct {
	Amount        int64                  `json:"amount"`
	Currency      string                 `json:"currency"`
	OrderID       string                 `json:"order_id"`
	CustomerEmail string                 `json:"customer_email"`
	CustomerName  string                 `json:"customer_name"`
	ReturnURL     string                 `json:"return_url"`
	WebhookURL    string                 `json:"webhook_url"`
	Description   string                 `json:"description,omitempty"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
}
type PaymentResponseData struct {
	ID         string `json:"id"`
	PaymentURL string `json:"payment_url"`
	Status     string `json:"status"`
	Amount     int64  `json:"amount"`
	Currency   string `json:"currency"`
	CreatedAt  string `json:"created_at"`
}

type APIResponse struct {
	Success bool                `json:"success"`
	Data    PaymentResponseData `json:"data"`
	Error   string              `json:"error,omitempty"`
}
type CallbackData struct {
	OrderID       string  `json:"order_id"`
	PaymentStatus string  `json:"payment_status"`
	TotalAmount   float64 `json:"total_amount"`
	AccountNumber string  `json:"account_number"`
	SelectedBank  string  `json:"selected_bank"`
}
