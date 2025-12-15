package main

import (
	"database/sql"
	"e-commerce/internal/managers/config-manager"
	"e-commerce/internal/managers/smsmanger"
	"e-commerce/internal/repository"
	"e-commerce/internal/service/authService"
	"e-commerce/internal/service/callbackservice"
	"e-commerce/internal/service/cartservice"
	"e-commerce/internal/service/chapservice"
	"e-commerce/internal/service/checkoutservice"
	"e-commerce/internal/service/orderservice"
	"e-commerce/internal/service/productservice"
	"e-commerce/internal/service/userService"
	"e-commerce/middlewares"
	"e-commerce/pkg/db"
	"e-commerce/server/handlers"
	"fmt"
	"net/http"

	_ "github.com/go-sql-driver/mysql"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/rs/zerolog/log"
)

func main() {
	// Load configuration
	config, err := configmanager.LoadConfig()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}

	// Initialize database
	dsn := db.GetMysqlDsn(config)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer db.Close()

	// Ping database
	if err := db.Ping(); err != nil {
		log.Fatal().Err(err).Msg("Failed to ping database")
	}

	// Initialize repositories
	dbRepo := repository.NewRepository(db)
	userRepo := repository.NewUserRepository(dbRepo)
	productRepo := repository.NewProductRepository(dbRepo)
	cartRepo := repository.NewCartRepository(dbRepo)
	orderRepo := repository.NewOrderRepository(dbRepo)
	paymentRepo := repository.NewPaymentRepository(dbRepo)

	// Initialize services
	authService := authservice.NewAuthService(userRepo, "your-secret-key")
	productService := productservice.NewProductService(productRepo)
	cartService := cartservice.NewCartService(cartRepo, productRepo)
	chapService := chapservice.NewChapService(config.Chap.APIKey, config.Chap.BaseURL, config.Chap.WebhookSecret)
	checkoutService := checkoutservice.NewCheckoutService(cartRepo, orderRepo, productRepo, paymentRepo, chapService, "http://localhost:8080", "http://localhost:8080/webhook", "http://localhost:3000")
	smsService := smsmanger.NewSmsService()
	callbackService := callbackservice.NewCallbackService(orderRepo, paymentRepo, chapService, smsService)
	orderService := orderservice.NewOrderService(orderRepo, productRepo)
	userService := userService.NewUserService(userRepo)

	// Initialize handlers
	handler := hnadlers.NewHandler(authService, productService, cartService, checkoutService, callbackService, orderService, userService)

	// Initialize router
	r := chi.NewRouter()

	// Middlewares
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300, // Maximum value not ignored by any major browsers
	}))

	// Public routes
	r.Post("/register", handler.HandleRegisterUser)
	r.Post("/login", handler.Login)
	r.Get("/products", handler.GetALLProducts) // Get all products
	r.Get("/products/{productUUID}", handler.GetProductByUUID)

	// Public callback/webhook routes
	r.Post("/api/v1/payment-callback", handler.HandlePaymentCallback)

	// Authenticated routes
	r.Group(func(r chi.Router) {
		r.Use(middlewares.AuthMiddleware(authService))

		// User routes
		r.Get("/profile", handler.GetUserProfile)
		r.Put("/profile", handler.UpdateUserProfile)
		r.Delete("/profile", handler.DeleteUser)

		// Product routes
		r.Post("/products", handler.CreateProduct) // Admin only
		r.Put("/products/{productUUID}", handler.UpdateProduct)
		r.Delete("/products/{productUUID}", handler.DeleteProduct)
		r.Patch("/products/{productUUID}/stock", handler.UpdateProductStock)

		// Cart routes
		r.Post("/cart", handler.AddToCart)
		r.Get("/cart", handler.GetCart)
		r.Put("/cart/{productUUID}", handler.UpdateCartItem)
		r.Delete("/cart/{productUUID}", handler.RemoveFromCart)
		r.Delete("/cart", handler.ClearCart)

		// Checkout routes
		r.Post("/checkout", handler.Checkout)
		r.Post("/checkout/{orderUUID}/pay", handler.ProcessPayment)
		r.Get("/checkout/{transactionID}/status", handler.GetPaymentStatus)

		// Order routes
		r.Get("/orders", handler.GetUserOrders)
		r.Get("/orders/{orderUUID}", handler.GetOrder)
		r.Get("/orders/{orderUUID}/items", handler.GetOrderItems)
		r.Patch("/orders/{orderUUID}/status", handler.UpdateOrderStatus) // Admin only
	})

	// Start server
	port := 8080
	log.Info().Msgf("Server started on port %d", port)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", port), r); err != nil {
		log.Fatal().Err(err).Msg("Failed to start server")
	}
}