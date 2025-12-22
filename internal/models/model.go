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

// Location represents a geographical address
type Location struct {
	ID      int    `json:"id"`
	Town    string `json:"town"`
	Country string `json:"country"`
	Region  string `json:"region"`
	Kebele  string `json:"kebele,omitempty"`
	Woreda  string `json:"woreda,omitempty"`
}

// Customer links a user account to a location
type Customer struct {
	ID         int       `json:"id"`
	AccountID  int       `json:"accountId"`
	LocationID int       `json:"locationId,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Location *Location `json:"location,omitempty"` // Joined field
	User     *User     `json:"user,omitempty"`     // Joined field
}

type Order struct {
	ID                int       `json:"id"`
	UUID              string    `json:"uuid"`
	UserID            int       `json:"user_id"`
	LocationID        int       `json:"location_id,omitempty"` // New: Foreign key to locations
	TotalAmount       float64   `json:"total_amount"`
	Status            string    `json:"status"`
	PaymentMethod     string    `json:"payment_method"`
	PaymentStatus     string    `json:"payment_status"`
	ChapTransactionID string    `json:"chap_transaction_id,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`

	Location *Location `json:"location,omitempty"` // Joined field
	Items    []OrderItem `json:"items,omitempty"` // Joined field
	Customer *Customer `json:"customer,omitempty"` // Joined field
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

// Notification for user events
type Notification struct {
	ID        int       `json:"id"`
	UserID    int       `json:"userId"`
	Type      string    `json:"type"`
	Message   string    `json:"message"`
	Metadata  string    `json:"metadata,omitempty"` // JSON string
	IsRead    bool      `json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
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

// ChapaInitializeRequest is the request body for initializing a payment with Chapa
type ChapaInitializeRequest struct {
	Amount        string            `json:"amount"`
	Currency      string            `json:"currency"`
	Email         string            `json:"email"`
	FirstName     string            `json:"first_name"`
	LastName      string            `json:"last_name"`
	PhoneNumber   string            `json:"phone_number"`
	TxRef         string            `json:"tx_ref"`
	CallbackURL   string            `json:"callback_url"`
	ReturnURL     string            `json:"return_url"`
	Customization ChapaCustomization `json:"customization"`
	Meta          ChapaMeta         `json:"meta"`
}

// ChapaCustomization holds customization data for Chapa payment
type ChapaCustomization struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// ChapaMeta holds meta data for Chapa payment
type ChapaMeta struct {
	OrderID   string `json:"orderId"`
	TxRef     string `json:"tx_ref"`
	AccountID string `json:"accountId"`
}

// ChapaInitializeResponse is the response from Chapa when initializing a payment
type ChapaInitializeResponse struct {
	Message string                    `json:"message"`
	Status  string                    `json:"status"`
	Data    ChapaInitializeResponseData `json:"data"`
}

// ChapaInitializeResponseData holds the checkout URL
type ChapaInitializeResponseData struct {
	CheckoutURL string `json:"checkout_url"`
}

// ChapaVerifyResponse is the response from Chapa when verifying a payment
type ChapaVerifyResponse struct {
	Message string      `json:"message"`
	Status  string      `json:"status"`
	Data    interface{} `json:"data"` // Can be dynamic based on success/failure
}

