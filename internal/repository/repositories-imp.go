package repository

import (
	"context"
	"database/sql"
	"e-commerce/internal/models"
	"fmt"
)

// dbRepo is a base repository that holds the database connection.
type dbRepo struct {
	DB *sql.DB
}

// NewRepository creates a new base repository.
func NewRepository(db *sql.DB) *dbRepo {
	return &dbRepo{DB: db}
}

// userRepository implements the UserRepository interface.
type userRepository struct {
	*dbRepo
}

// NewUserRepository creates a new user repository.
func NewUserRepository(repo *dbRepo) UserRepository {
	return &userRepository{dbRepo: repo}
}

func (r *userRepository) Create(ctx context.Context, user *models.User) error {
	query := "INSERT INTO users (uuid, name, email, phone, password_hash, role, is_verified) VALUES (?, ?, ?, ?, ?, ?, ?)"
	_, err := r.DB.ExecContext(ctx, query, user.UUID, user.Name, user.Email, user.Phone, user.PasswordHash, user.Role, user.IsVerified)
	return err
}

func (r *userRepository) FindByID(ctx context.Context, id int) (*models.User, error) {
	query := "SELECT id, uuid, name, email, phone, password_hash, role, is_verified, created_at, updated_at FROM users WHERE id = ?"
	row := r.DB.QueryRowContext(ctx, query, id)
	user := &models.User{}
	err := row.Scan(&user.ID, &user.UUID, &user.Name, &user.Email, &user.Phone, &user.PasswordHash, &user.Role, &user.IsVerified, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	query := "SELECT id, uuid, name, email, phone, password_hash, role, is_verified, created_at, updated_at FROM users WHERE email = ?"
	row := r.DB.QueryRowContext(ctx, query, email)
	user := &models.User{}
	err := row.Scan(&user.ID, &user.UUID, &user.Name, &user.Email, &user.Phone, &user.PasswordHash, &user.Role, &user.IsVerified, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *userRepository) FindByUUID(ctx context.Context, uuid string) (*models.User, error) {
	query := "SELECT id, uuid, name, email, phone, password_hash, role, is_verified, created_at, updated_at FROM users WHERE uuid = ?"
	row := r.DB.QueryRowContext(ctx, query, uuid)
	user := &models.User{}
	err := row.Scan(&user.ID, &user.UUID, &user.Name, &user.Email, &user.Phone, &user.PasswordHash, &user.Role, &user.IsVerified, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *userRepository) Update(ctx context.Context, user *models.User) error {
	query := "UPDATE users SET name = ?, email = ?, phone = ?, password_hash = ?, role = ?, is_verified = ? WHERE id = ?"
	_, err := r.DB.ExecContext(ctx, query, user.Name, user.Email, user.Phone, user.PasswordHash, user.Role, user.IsVerified, user.ID)
	return err
}

func (r *userRepository) Delete(ctx context.Context, id int) error {
	query := "DELETE FROM users WHERE id = ?"
	_, err := r.DB.ExecContext(ctx, query, id)
	return err
}

// productRepository implements the ProductRepository interface.
type productRepository struct {
	*dbRepo
}

// NewProductRepository creates a new product repository.
func NewProductRepository(repo *dbRepo) ProductRepository {
	return &productRepository{dbRepo: repo}
}

func (r *productRepository) Create(ctx context.Context, product *models.Product) error {
	query := "INSERT INTO products (uuid, name, description, price, stock_quantity, category, image_url, is_active) VALUES (?, ?, ?, ?, ?, ?, ?, ?)"
	_, err := r.DB.ExecContext(ctx, query, product.UUID, product.Name, product.Description, product.Price, product.StockQuantity, product.Category, product.ImageURL, product.IsActive)
	return err
}

func (r *productRepository) FindByID(ctx context.Context, id int) (*models.Product, error) {
	query := "SELECT id, uuid, name, description, price, stock_quantity, category, image_url, is_active, created_at, updated_at FROM products WHERE id = ?"
	row := r.DB.QueryRowContext(ctx, query, id)
	product := &models.Product{}
	err := row.Scan(&product.ID, &product.UUID, &product.Name, &product.Description, &product.Price, &product.StockQuantity, &product.Category, &product.ImageURL, &product.IsActive, &product.CreatedAt, &product.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return product, nil
}

func (r *productRepository) FindByUUID(ctx context.Context, uuid string) (*models.Product, error) {
	query := "SELECT id, uuid, name, description, price, stock_quantity, category, image_url, is_active, created_at, updated_at FROM products WHERE uuid = ?"
	row := r.DB.QueryRowContext(ctx, query, uuid)
	product := &models.Product{}
	err := row.Scan(&product.ID, &product.UUID, &product.Name, &product.Description, &product.Price, &product.StockQuantity, &product.Category, &product.ImageURL, &product.IsActive, &product.CreatedAt, &product.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return product, nil
}

func (r *productRepository) FindAll(ctx context.Context, page, limit int) ([]*models.Product, error) {
	query := "SELECT id, uuid, name, description, price, stock_quantity, category, image_url, is_active, created_at, updated_at FROM products LIMIT ? OFFSET ?"
	rows, err := r.DB.QueryContext(ctx, query, limit, (page-1)*limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := []*models.Product{}
	for rows.Next() {
		product := &models.Product{}
		err := rows.Scan(&product.ID, &product.UUID, &product.Name, &product.Description, &product.Price, &product.StockQuantity, &product.Category, &product.ImageURL, &product.IsActive, &product.CreatedAt, &product.UpdatedAt)
		if err != nil {
			return nil, err
		}
		products = append(products, product)
	}
	return products, nil
}

func (r *productRepository) Update(ctx context.Context, product *models.Product) error {
	query := "UPDATE products SET name = ?, description = ?, price = ?, stock_quantity = ?, category = ?, image_url = ?, is_active = ? WHERE id = ?"
	_, err := r.DB.ExecContext(ctx, query, product.Name, product.Description, product.Price, product.StockQuantity, product.Category, product.ImageURL, product.IsActive, product.ID)
	return err
}

func (r *productRepository) Delete(ctx context.Context, id int) error {
	query := "DELETE FROM products WHERE id = ?"
	_, err := r.DB.ExecContext(ctx, query, id)
	return err
}

func (r *productRepository) UpdateStock(ctx context.Context, productID, quantity int) error {
	query := "UPDATE products SET stock_quantity = stock_quantity - ? WHERE id = ?"
	_, err := r.DB.ExecContext(ctx, query, quantity, productID)
	return err
}

// cartRepository implements the CartRepository interface.
type cartRepository struct {
	*dbRepo
}

// NewCartRepository creates a new cart repository.
func NewCartRepository(repo *dbRepo) CartRepository {
	return &cartRepository{dbRepo: repo}
}

func (r *cartRepository) AddItem(ctx context.Context, cart *models.Cart) error {
	query := "INSERT INTO carts (uuid, user_id, product_id, quantity) VALUES (?, ?, ?, ?)"
	_, err := r.DB.ExecContext(ctx, query, cart.UUID, cart.UserID, cart.ProductID, cart.Quantity)
	return err
}

func (r *cartRepository) GetUserCart(ctx context.Context, userID int) ([]*models.Cart, error) {
	query := "SELECT id, uuid, user_id, product_id, quantity, created_at, updated_at FROM carts WHERE user_id = ?"
	rows, err := r.DB.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	carts := []*models.Cart{}
	for rows.Next() {
		cart := &models.Cart{}
		err := rows.Scan(&cart.ID, &cart.UUID, &cart.UserID, &cart.ProductID, &cart.Quantity, &cart.CreatedAt, &cart.UpdatedAt)
		if err != nil {
			return nil, err
		}
		carts = append(carts, cart)
	}
	return carts, nil
}

func (r *cartRepository) UpdateItem(ctx context.Context, cart *models.Cart) error {
	query := "UPDATE carts SET quantity = ? WHERE user_id = ? AND product_id = ?"
	_, err := r.DB.ExecContext(ctx, query, cart.Quantity, cart.UserID, cart.ProductID)
	return err
}

func (r *cartRepository) RemoveItem(ctx context.Context, userID, productID int) error {
	query := "DELETE FROM carts WHERE user_id = ? AND product_id = ?"
	_, err := r.DB.ExecContext(ctx, query, userID, productID)
	return err
}

func (r *cartRepository) ClearCart(ctx context.Context, userID int) error {
	query := "DELETE FROM carts WHERE user_id = ?"
	_, err := r.DB.ExecContext(ctx, query, userID)
	return err
}

func (r *cartRepository) GetCartItem(ctx context.Context, userID, productID int) (*models.Cart, error) {
	query := "SELECT id, uuid, user_id, product_id, quantity, created_at, updated_at FROM carts WHERE user_id = ? AND product_id = ?"
	row := r.DB.QueryRowContext(ctx, query, userID, productID)
	cart := &models.Cart{}
	err := row.Scan(&cart.ID, &cart.UUID, &cart.UserID, &cart.ProductID, &cart.Quantity, &cart.CreatedAt, &cart.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return cart, nil
}

// orderRepository implements the OrderRepository interface.
type orderRepository struct {
	*dbRepo
}

// NewOrderRepository creates a new order repository.
func NewOrderRepository(repo *dbRepo) OrderRepository {
	return &orderRepository{dbRepo: repo}
}

func (r *orderRepository) Create(ctx context.Context, order *models.Order) error {
	query := "INSERT INTO orders (uuid, user_id, location_id, total_amount, status, payment_method, payment_status, chap_transaction_id) VALUES (?, ?, ?, ?, ?, ?, ?, ?)"
	result, err := r.DB.ExecContext(ctx, query, order.UUID, order.UserID, order.LocationID, order.TotalAmount, order.Status, order.PaymentMethod, order.PaymentStatus, order.ChapTransactionID)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	order.ID = int(id)
	return nil
}

func (r *orderRepository) FindByID(ctx context.Context, id int) (*models.Order, error) {
	orderQuery := `
        SELECT
            o.id, o.uuid, o.user_id, o.location_id, o.total_amount, o.status, o.payment_method, o.payment_status, o.chap_transaction_id, o.created_at, o.updated_at,
            l.id, l.town, l.country, l.region, l.kebele, l.woreda
        FROM orders o
        LEFT JOIN locations l ON o.location_id = l.id
        WHERE o.id = ?`
	row := r.DB.QueryRowContext(ctx, orderQuery, id)
	order := &models.Order{}
	order.Location = &models.Location{} // Initialize Location struct

	var locationID sql.NullInt64 // Use NullInt64 for nullable foreign key
	err := row.Scan(
		&order.ID, &order.UUID, &order.UserID, &locationID, &order.TotalAmount, &order.Status,
		&order.PaymentMethod, &order.PaymentStatus, &order.ChapTransactionID, &order.CreatedAt, &order.UpdatedAt,
		&order.Location.ID, &order.Location.Town, &order.Location.Country, &order.Location.Region,
		&order.Location.Kebele, &order.Location.Woreda,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // No order found
		}
		return nil, fmt.Errorf("error scanning order with location: %w", err)
	}

	if locationID.Valid {
		order.Location.ID = int(locationID.Int64)
	} else {
		order.Location = nil // No location linked
	}

	// Fetch order items
	items, err := r.getOrderItemsInternal(ctx, order.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get order items for order %d: %w", order.ID, err)
	}
	order.Items = items

	return order, nil
}

func (r *orderRepository) FindByUUID(ctx context.Context, uuid string) (*models.Order, error) {
	orderQuery := `
        SELECT
            o.id, o.uuid, o.user_id, o.location_id, o.total_amount, o.status, o.payment_method, o.payment_status, o.chap_transaction_id, o.created_at, o.updated_at,
            l.id, l.town, l.country, l.region, l.kebele, l.woreda
        FROM orders o
        LEFT JOIN locations l ON o.location_id = l.id
        WHERE o.uuid = ?`
	row := r.DB.QueryRowContext(ctx, orderQuery, uuid)
	order := &models.Order{}
	order.Location = &models.Location{}

	var locationID sql.NullInt64
	err := row.Scan(
		&order.ID, &order.UUID, &order.UserID, &locationID, &order.TotalAmount, &order.Status,
		&order.PaymentMethod, &order.PaymentStatus, &order.ChapTransactionID, &order.CreatedAt, &order.UpdatedAt,
		&order.Location.ID, &order.Location.Town, &order.Location.Country, &order.Location.Region,
		&order.Location.Kebele, &order.Location.Woreda,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("error scanning order by UUID with location: %w", err)
	}

	if locationID.Valid {
		order.Location.ID = int(locationID.Int64)
	} else {
		order.Location = nil
	}

	// Fetch order items
	items, err := r.getOrderItemsInternal(ctx, order.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get order items for order %s: %w", order.UUID, err)
	}
	order.Items = items

	return order, nil
}

func (r *orderRepository) FindByUserID(ctx context.Context, userID int, page, limit int) ([]*models.Order, error) {
	query := `
        SELECT
            o.id, o.uuid, o.user_id, o.location_id, o.total_amount, o.status, o.payment_method, o.payment_status, o.chap_transaction_id, o.created_at, o.updated_at,
            l.id, l.town, l.country, l.region, l.kebele, l.woreda
        FROM orders o
        LEFT JOIN locations l ON o.location_id = l.id
        WHERE o.user_id = ?
        ORDER BY o.created_at DESC
        LIMIT ? OFFSET ?`
	rows, err := r.DB.QueryContext(ctx, query, userID, limit, (page-1)*limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := []*models.Order{}
	for rows.Next() {
		order := &models.Order{}
		order.Location = &models.Location{}

		var locationID sql.NullInt64
		err := rows.Scan(
			&order.ID, &order.UUID, &order.UserID, &locationID, &order.TotalAmount, &order.Status,
			&order.PaymentMethod, &order.PaymentStatus, &order.ChapTransactionID, &order.CreatedAt, &order.UpdatedAt,
			&order.Location.ID, &order.Location.Town, &order.Location.Country, &order.Location.Region,
			&order.Location.Kebele, &order.Location.Woreda,
		)
		if err != nil {
			return nil, fmt.Errorf("error scanning user orders with location: %w", err)
		}

		if locationID.Valid {
			order.Location.ID = int(locationID.Int64)
		} else {
			order.Location = nil
		}

		// Fetch order items for each order
		items, err := r.getOrderItemsInternal(ctx, order.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get order items for order %s: %w", order.UUID, err)
		}
		order.Items = items
		orders = append(orders, order)
	}
	return orders, nil
}

func (r *orderRepository) FindAllOrders(ctx context.Context, page, limit int) ([]*models.Order, error) {
	query := `
        SELECT
            o.id, o.uuid, o.user_id, o.location_id, o.total_amount, o.status, o.payment_method, o.payment_status, o.chap_transaction_id, o.created_at, o.updated_at,
            l.id, l.town, l.country, l.region, l.kebele, l.woreda,
            u.id, u.uuid, u.name, u.email, u.phone, u.role, u.is_verified, u.created_at, u.updated_at
        FROM orders o
        LEFT JOIN locations l ON o.location_id = l.id
        LEFT JOIN users u ON o.user_id = u.id
        ORDER BY o.created_at DESC
        LIMIT ? OFFSET ?`
	rows, err := r.DB.QueryContext(ctx, query, limit, (page-1)*limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := []*models.Order{}
	for rows.Next() {
		order := &models.Order{}
		order.Location = &models.Location{}
		order.Customer = &models.Customer{}
		order.Customer.User = &models.User{} // Assuming Customer has an Account (User)

		var locationID sql.NullInt64

		err := rows.Scan(
			&order.ID, &order.UUID, &order.UserID, &locationID, &order.TotalAmount, &order.Status,
			&order.PaymentMethod, &order.PaymentStatus, &order.ChapTransactionID, &order.CreatedAt, &order.UpdatedAt,
			&order.Location.ID, &order.Location.Town, &order.Location.Country, &order.Location.Region,
			&order.Location.Kebele, &order.Location.Woreda,
			&order.Customer.User.ID, &order.Customer.User.UUID, &order.Customer.User.Name,
			&order.Customer.User.Email, &order.Customer.User.Phone, &order.Customer.User.Role,
			&order.Customer.User.IsVerified, &order.Customer.User.CreatedAt, &order.Customer.User.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error scanning all orders with joins: %w", err)
		}

		if locationID.Valid {
			order.Location.ID = int(locationID.Int64)
		} else {
			order.Location = nil
		}

		// Set Customer Account ID from User ID
		order.Customer.AccountID = order.UserID

		// Fetch order items for each order
		items, err := r.getOrderItemsInternal(ctx, order.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get order items for order %s: %w", order.UUID, err)
		}
		order.Items = items
		orders = append(orders, order)
	}
	return orders, nil
}

func (r *orderRepository) UpdateStatus(ctx context.Context, orderID int, paymentStatus string) error {
	query := "UPDATE orders SET  payment_status = ? WHERE id = ?"
	_, err := r.DB.ExecContext(ctx, query, paymentStatus, orderID)
	return err
}

func (r *orderRepository) Delete(ctx context.Context, orderID int) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction for order deletion: %w", err)
	}
	defer tx.Rollback() // Rollback on error

	// Delete order items first
	_, err = tx.ExecContext(ctx, "DELETE FROM order_items WHERE order_id = ?", orderID)
	if err != nil {
		return fmt.Errorf("failed to delete order items: %w", err)
	}

	// Then delete the order
	_, err = tx.ExecContext(ctx, "DELETE FROM orders WHERE id = ?", orderID)
	if err != nil {
		return fmt.Errorf("failed to delete order: %w", err)
	}

	return tx.Commit()
}

func (r *orderRepository) FindOrderItemsByOrderID(ctx context.Context, orderID int) ([]models.OrderItem, error) {
	return r.getOrderItemsInternal(ctx, orderID)
}

// Helper to get order items for a given order ID
func (r *orderRepository) getOrderItemsInternal(ctx context.Context, orderID int) ([]models.OrderItem, error) {
	query := "SELECT id, order_id, product_id, quantity, price, subtotal FROM order_items WHERE order_id = ?"
	rows, err := r.DB.QueryContext(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []models.OrderItem{}
	for rows.Next() {
		item := models.OrderItem{}
		err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.Quantity, &item.Price, &item.Subtotal)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

// locationRepository implements the LocationRepository interface.
type locationRepository struct {
	*dbRepo
}

// NewLocationRepository creates a new location repository.
func NewLocationRepository(repo *dbRepo) LocationRepository {
	return &locationRepository{dbRepo: repo}
}

func (r *locationRepository) Create(ctx context.Context, location *models.Location) (int, error) {
	query := "INSERT INTO locations (town, country, region, kebele, woreda) VALUES (?, ?, ?, ?, ?)"
	result, err := r.DB.ExecContext(ctx, query, location.Town, location.Country, location.Region, location.Kebele, location.Woreda)
	if err != nil {
		return 0, fmt.Errorf("failed to create location: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get last insert ID for location: %w", err)
	}
	return int(id), nil
}

func (r *locationRepository) FindByDetails(ctx context.Context, town, country, region, kebele, woreda string) (*models.Location, error) {
	query := "SELECT id, town, country, region, kebele, woreda FROM locations WHERE town = ? AND country = ? AND region = ? AND kebele = ? AND woreda = ?"
	row := r.DB.QueryRowContext(ctx, query, town, country, region, kebele, woreda)
	location := &models.Location{}
	err := row.Scan(&location.ID, &location.Town, &location.Country, &location.Region, &location.Kebele, &location.Woreda)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Not found
		}
		return nil, fmt.Errorf("failed to find location by details: %w", err)
	}
	return location, nil
}

// customerRepository implements the CustomerRepository interface.
type customerRepository struct {
	*dbRepo
}

// NewCustomerRepository creates a new customer repository.
func NewCustomerRepository(repo *dbRepo) CustomerRepository {
	return &customerRepository{dbRepo: repo}
}

func (r *customerRepository) Create(ctx context.Context, customer *models.Customer) error {
	query := "INSERT INTO customers (account_id, location_id) VALUES (?, ?)"
	_, err := r.DB.ExecContext(ctx, query, customer.AccountID, customer.LocationID)
	return err
}

func (r *customerRepository) FindByAccountID(ctx context.Context, accountID int) (*models.Customer, error) {
	query := `
		SELECT c.id, c.account_id, c.location_id,
		       l.id, l.town, l.country, l.region, l.kebele, l.woreda
		FROM customers c
		LEFT JOIN locations l ON c.location_id = l.id
		WHERE c.account_id = ?`
	row := r.DB.QueryRowContext(ctx, query, accountID)
	customer := &models.Customer{}
	customer.Location = &models.Location{}

	var locationID sql.NullInt64
	err := row.Scan(
		&customer.ID, &customer.AccountID, &locationID,
		&customer.Location.ID, &customer.Location.Town, &customer.Location.Country,
		&customer.Location.Region, &customer.Location.Kebele, &customer.Location.Woreda,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find customer by account ID: %w", err)
	}

	if locationID.Valid {
		customer.Location.ID = int(locationID.Int64)
	} else {
		customer.Location = nil
	}
	return customer, nil
}

func (r *customerRepository) Update(ctx context.Context, customer *models.Customer) error {
	query := "UPDATE customers SET location_id = ? WHERE id = ?"
	_, err := r.DB.ExecContext(ctx, query, customer.LocationID, customer.ID)
	return err
}

// notificationRepository implements the NotificationRepository interface.
type notificationRepository struct {
	*dbRepo
}

// NewNotificationRepository creates a new notification repository.
func NewNotificationRepository(repo *dbRepo) NotificationRepository {
	return &notificationRepository{dbRepo: repo}
}

func (r *notificationRepository) Create(ctx context.Context, notification *models.Notification) error {
	query := "INSERT INTO notifications (user_id, type, message, metadata, is_read) VALUES (?, ?, ?, ?, ?)"
	_, err := r.DB.ExecContext(ctx, query, notification.UserID, notification.Type, notification.Message, notification.Metadata, notification.IsRead)
	return err
}

func (r *notificationRepository) FindByUserID(ctx context.Context, userID int, page, limit int) ([]*models.Notification, error) {
	query := "SELECT id, user_id, type, message, metadata, is_read, created_at FROM notifications WHERE user_id = ? ORDER BY created_at DESC LIMIT ? OFFSET ?"
	rows, err := r.DB.QueryContext(ctx, query, userID, limit, (page-1)*limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get notifications by user ID: %w", err)
	}
	defer rows.Close()

	notifications := []*models.Notification{}
	for rows.Next() {
		notification := &models.Notification{}
		err := rows.Scan(&notification.ID, &notification.UserID, &notification.Type, &notification.Message, &notification.Metadata, &notification.IsRead, &notification.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan notification: %w", err)
		}
		notifications = append(notifications, notification)
	}
	return notifications, nil
}

func (r *notificationRepository) MarkAsRead(ctx context.Context, notificationID int) error {
	query := "UPDATE notifications SET is_read = TRUE WHERE id = ?"
	_, err := r.DB.ExecContext(ctx, query, notificationID)
	return err
}
