package main

import (
	"database/sql"
	configmanager "e-commerce/internal/managers/config-manager"
	"e-commerce/internal/repository"
	authservice "e-commerce/internal/service/authService"
	"e-commerce/internal/service/cartservice"
	"e-commerce/internal/service/chapservice"
	"e-commerce/internal/service/checkoutservice"
	"e-commerce/internal/service/notificationservice"
	"e-commerce/internal/service/orderservice"
	"e-commerce/internal/service/productservice"
	"e-commerce/internal/service/userService"
	"e-commerce/middlewares"
	"e-commerce/pkg/db"
	handlers "e-commerce/server/handlers"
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
	locationRepo := repository.NewLocationRepository(dbRepo)
	customerRepo := repository.NewCustomerRepository(dbRepo)
	notificationRepo := repository.NewNotificationRepository(dbRepo)

	// Initialize services
	authService := authservice.NewAuthService(userRepo, "your-secret-key")
	productService := productservice.NewProductService(productRepo)
	cartService := cartservice.NewCartService(cartRepo, productRepo)
	chapService := chapservice.NewChapService(config.Chap.APIKey)
	checkoutService := checkoutservice.NewCheckoutService(cartRepo, orderRepo, productRepo, chapService, locationRepo, customerRepo)
	notificationService := notificationservice.NewNotificationService(notificationRepo)
	orderService := orderservice.NewOrderService(orderRepo, productRepo, notificationService)
	userService := userService.NewUserService(userRepo)

	// Initialize handlers
	handler := handlers.NewHandler(authService, productService, cartService, checkoutService, orderService, userService, config.Server.BaseURL)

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
	r.Get("/products", handler.GetAllProducts) // Get all products
	r.Get("/products/{productUUID}", handler.GetProduct)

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
		r.Patch("/products/{productUUID}/stock", handler.UpdateStock)

		// Cart routes
		r.Post("/cart", handler.AddToCart)
		r.Get("/cart", handler.GetCart)
		r.Put("/cart/{productUUID}", handler.UpdateCartItem)
		r.Delete("/cart/{productUUID}", handler.RemoveFromCart)
		r.Delete("/cart", handler.ClearCart)

		// Payment routes
		r.Post("/pay", handler.HandleCreatePayment)
		r.Get("/verify/{tx_ref}", handler.VerifyPayment)
		r.Post("/webhook/payment", handler.HandlePaymentCallback)

		// Order routes
		r.Get("/orders", handler.GetUserOrders)
		r.Get("/orders/{orderUUID}", handler.GetOrder)
		r.Patch("/orders/{orderUUID}/status", handler.UpdateOrderStatus)
	})

	// Start server
	port := 8080
	log.Info().Msgf("Server started on port %d", port)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", port), r); err != nil {
		log.Fatal().Err(err).Msg("Failed to start server")
	}
}
