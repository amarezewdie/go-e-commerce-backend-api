package hnadlers

import (
	"e-commerce/internal/models"
	authservice "e-commerce/internal/service/authService"
	"e-commerce/internal/service/callbackservice"
	"e-commerce/internal/service/cartservice"
	"e-commerce/internal/service/checkoutservice"
	"e-commerce/internal/service/orderservice"
	"e-commerce/internal/service/productservice"
	"e-commerce/internal/service/userService"
	"e-commerce/pkg/http/responses"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

type Handler struct {
	authService     authservice.Authservice
	productService  productservice.Productservice
	cartService     cartservice.CartService
	checkoutService checkoutservice.CheckoutService
	callbackService callbackservice.CallbackService
	orderService    orderservice.OrderService
	userService     userService.UserService
}

func NewHandler(
	authService authservice.Authservice,
	productService productservice.Productservice,
	cartService cartservice.CartService,
	checkoutService checkoutservice.CheckoutService,
	callbackService callbackservice.CallbackService,
	orderService orderservice.OrderService,
	userService userService.UserService,
) *Handler {
	return &Handler{
		authService:     authService,
		productService:  productService,
		cartService:     cartService,
		checkoutService: checkoutService,
		callbackService: callbackService,
		orderService:    orderService,
		userService:     userService,
	}
}

// Auth Handlers
func (h *Handler) HandleRegisterUser(w http.ResponseWriter, r *http.Request) {
	var RegisterReq struct {
		Name     string `json:"name" validate:"required"`
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required,min=6"`
		Phone    string `json:"phone,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&RegisterReq); err != nil {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Invalid request body", nil)
		return
	}

	user := &models.User{
		UUID:         models.GenerateUUID(),
		Name:         RegisterReq.Name,
		Email:        RegisterReq.Email,
		Phone:        RegisterReq.Phone,
		PasswordHash: RegisterReq.Password,
		Role:         "user",
	}

	authResp, err := h.authService.RegisterUser(r.Context(), user)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, err.Error(), nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusCreated, true, "User registered successfully", authResp)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.AuthRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Invalid request body", nil)
		return
	}

	authResp, err := h.authService.LoginUser(r.Context(), req.Email, req.Password)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusUnauthorized, false, "Invalid credentials", nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "Login successful", authResp)
}

// Product Handlers
func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var productReq models.Product
	if err := json.NewDecoder(r.Body).Decode(&productReq); err != nil {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Invalid request body", nil)
		return
	}

	if err := h.productService.CreateProduct(r.Context(), &productReq); err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusCreated, true, "Product created successfully", productReq)
}

func (h *Handler) GetProductByUUID(w http.ResponseWriter, r *http.Request) {
	productUUID := chi.URLParam(r, "productUUID")
	if productUUID == "" {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Product UUID is required", nil)
		return
	}

	product, err := h.productService.GetProduct(r.Context(), productUUID)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusNotFound, false, "Product not found", nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "Product retrieved successfully", product)
}

func (h *Handler) GetALLProducts(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	products, err := h.productService.GetALLProducts(r.Context(), page, limit)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "Products retrieved successfully", products)
}

func (h *Handler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	productUUID := chi.URLParam(r, "productUUID")
	if productUUID == "" {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Product UUID is required", nil)
		return
	}

	var productReq models.Product
	if err := json.NewDecoder(r.Body).Decode(&productReq); err != nil {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Invalid request body", nil)
		return
	}
	productReq.UUID = productUUID

	if err := h.productService.UpdateProduct(r.Context(), &productReq); err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "Product updated successfully", nil)
}

func (h *Handler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	productUUID := chi.URLParam(r, "productUUID")
	if productUUID == "" {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Product UUID is required", nil)
		return
	}

	if err := h.productService.DeleteProduct(r.Context(), productUUID); err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "Product deleted successfully", nil)
}

func (h *Handler) UpdateProductStock(w http.ResponseWriter, r *http.Request) {
	productUUID := chi.URLParam(r, "productUUID")
	if productUUID == "" {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Product UUID is required", nil)
		return
	}

	var req struct {
		Quantity int `json:"quantity"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Invalid request body", nil)
		return
	}

	if err := h.productService.UpdateStock(r.Context(), productUUID, req.Quantity); err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "Product stock updated successfully", nil)
}

// Cart Handlers
func (h *Handler) AddToCart(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	var req struct {
		ProductUUID string `json:"product_uuid"`
		Quantity    int    `json:"quantity"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Invalid request body", nil)
		return
	}

	if req.Quantity < 1 {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Quantity must be at least 1", nil)
		return
	}

	err := h.cartService.AddToCart(r.Context(), userID, req.ProductUUID, req.Quantity)
	if err != nil {
		log.Error().Err(err).Msg("Error in AddToCart handler")
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "Item added to cart", nil)
}

func (h *Handler) GetCart(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	cartItems, err := h.cartService.GetCart(r.Context(), userID)
	if err != nil {
		log.Error().Err(err).Msg("Error in GetCart handler")
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "Cart items retrieved successfully", cartItems)
}

func (h *Handler) UpdateCartItem(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	productUUID := chi.URLParam(r, "productUUID")
	if productUUID == "" {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Product UUID is required", nil)
		return
	}

	var req struct {
		Quantity int `json:"quantity"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Invalid request body", nil)
		return
	}

	if req.Quantity < 1 {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Quantity must be at least 1", nil)
		return
	}

	if err := h.cartService.UpdateCartItem(r.Context(), userID, productUUID, req.Quantity); err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "Cart item updated successfully", nil)
}

func (h *Handler) RemoveFromCart(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	productUUID := chi.URLParam(r, "productUUID")
	if productUUID == "" {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Product UUID is required", nil)
		return
	}

	if err := h.cartService.RemoveFromCart(r.Context(), userID, productUUID); err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "Item removed from cart", nil)
}

func (h *Handler) ClearCart(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	if err := h.cartService.ClearCart(r.Context(), userID); err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "Cart cleared successfully", nil)
}

// Checkout Handlers
func (h *Handler) Checkout(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	var req struct {
		ShippingAddress string `json:"shipping_address" validate:"required"`
		PaymentMethod   string `json:"payment_method" validate:"required"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Invalid request body", nil)
		return
	}

	order, err := h.checkoutService.CreateOrder(r.Context(), userID, req.ShippingAddress, req.PaymentMethod)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, err.Error(), nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusCreated, true, "Order created successfully", order)
}

func (h *Handler) ProcessPayment(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)
	orderUUID := chi.URLParam(r, "orderUUID")

	order, err := h.checkoutService.GetOrderByUUID(r.Context(), orderUUID)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusNotFound, false, "Order not found", nil)
		return
	}

	if order.UserID != userID {
		responses.WriteJSONResponse(w, http.StatusUnauthorized, false, "Unauthorized", nil)
		return
	}

	// In a real app, you'd get this from user service
	customerEmail := "customer@example.com"
	customerName := "Customer Name"

	paymentResp, err := h.checkoutService.ProcessPayment(r.Context(), order, customerEmail, customerName)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	if !paymentResp.Success {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, paymentResp.Error, nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "Payment initiated", paymentResp)
}

func (h *Handler) GetPaymentStatus(w http.ResponseWriter, r *http.Request) {
	transactionID := chi.URLParam(r, "transactionID")
	if transactionID == "" {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Transaction ID is required", nil)
		return
	}

	status, err := h.checkoutService.GetPaymentStatus(r.Context(), transactionID)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "Payment status retrieved successfully", map[string]string{"status": status})
}

func (h *Handler) HandlePaymentCallback(w http.ResponseWriter, r *http.Request) {
	h.callbackService.PaymentCallback(w, r)
}

// Order Handlers
func (h *Handler) GetOrder(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)
	orderUUID := chi.URLParam(r, "orderUUID")
	if orderUUID == "" {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Order UUID is required", nil)
		return
	}

	order, err := h.orderService.GetOrder(r.Context(), userID, orderUUID)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusNotFound, false, "Order not found", nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "Order retrieved successfully", order)
}

func (h *Handler) GetUserOrders(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	orders, err := h.orderService.GetUserOrders(r.Context(), userID, page, limit)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "User orders retrieved successfully", orders)
}

func (h *Handler) UpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	orderUUID := chi.URLParam(r, "orderUUID")
	if orderUUID == "" {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Order UUID is required", nil)
		return
	}

	var req struct {
		Status        string `json:"status"`
		PaymentStatus string `json:"payment_status,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Invalid request body", nil)
		return
	}

	if err := h.orderService.UpdateOrderStatus(r.Context(), orderUUID, req.Status, req.PaymentStatus); err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "Order status updated successfully", nil)
}

func (h *Handler) GetOrderItems(w http.ResponseWriter, r *http.Request) {
	orderUUID := chi.URLParam(r, "orderUUID")
	if orderUUID == "" {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Order UUID is required", nil)
		return
	}

	items, err := h.orderService.GetOrderItems(r.Context(), orderUUID)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusNotFound, false, "Order items not found", nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "Order items retrieved successfully", items)
}

// User Handlers
func (h *Handler) GetUserProfile(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	user, err := h.userService.GetUserProfile(r.Context(), userID)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusNotFound, false, "User profile not found", nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "User profile retrieved successfully", user)
}

func (h *Handler) UpdateUserProfile(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	var userReq models.User
	if err := json.NewDecoder(r.Body).Decode(&userReq); err != nil {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Invalid request body", nil)
		return
	}
	userReq.ID = userID

	if err := h.userService.UpdateUserProfile(r.Context(), &userReq); err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "User profile updated successfully", nil)
}

func (h *Handler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	if err := h.userService.DeleteUser(r.Context(), userID); err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "User deleted successfully", nil)
}

func GenerateUUID() string {
	return uuid.New().String()
}
