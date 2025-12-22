package handlers

import (
	authservice "e-commerce/internal/service/authService"
	"e-commerce/internal/service/cartservice"
	"e-commerce/internal/service/checkoutservice"
	"e-commerce/internal/service/orderservice"
	"e-commerce/internal/service/productservice"
	"e-commerce/internal/service/userService"
)

type Handler struct {
	AuthService     authservice.Authservice
	ProductService  productservice.Productservice
	CartService     cartservice.CartService
	CheckoutService checkoutservice.CheckoutService
	OrderService    orderservice.OrderService
	UserService     userService.UserService
	serverBaseURL   string
}

func NewHandler(
	authService authservice.Authservice,
	productService productservice.Productservice,
	cartService cartservice.CartService,
	checkoutService checkoutservice.CheckoutService,
	orderService orderservice.OrderService,
	userService userService.UserService,
	serverBaseURL string,
) *Handler {
	return &Handler{
		AuthService:     authService,
		ProductService:  productService,
		CartService:     cartService,
		CheckoutService: checkoutService,
		OrderService:    orderService,
		UserService:     userService,
		serverBaseURL:   serverBaseURL,
	}
}
