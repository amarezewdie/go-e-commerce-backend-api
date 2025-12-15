package repository



import (

	"context"

	"database/sql"

	"e-commerce/internal/models"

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
	query := "INSERT INTO orders (uuid, user_id, total_amount, status, shipping_address, payment_method, payment_status) VALUES (?, ?, ?, ?, ?, ?, ?)"
	result, err := r.DB.ExecContext(ctx, query, order.UUID, order.UserID, order.TotalAmount, order.Status, order.ShippingAddress, order.PaymentMethod, order.PaymentStatus)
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
	query := "SELECT id, uuid, user_id, total_amount, status, shipping_address, payment_method, payment_status, chap_transaction_id, chap_payment_url, created_at, updated_at FROM orders WHERE id = ?"
	row := r.DB.QueryRowContext(ctx, query, id)
	order := &models.Order{}
	err := row.Scan(&order.ID, &order.UUID, &order.UserID, &order.TotalAmount, &order.Status, &order.ShippingAddress, &order.PaymentMethod, &order.PaymentStatus, &order.ChapTransactionID, &order.ChapPaymentURL, &order.CreatedAt, &order.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return order, nil
}

func (r *orderRepository) FindByUUID(ctx context.Context, uuid string) (*models.Order, error) {
	query := "SELECT id, uuid, user_id, total_amount, status, shipping_address, payment_method, payment_status, chap_transaction_id, chap_payment_url, created_at, updated_at FROM orders WHERE uuid = ?"
	row := r.DB.QueryRowContext(ctx, query, uuid)
	order := &models.Order{}
	err := row.Scan(&order.ID, &order.UUID, &order.UserID, &order.TotalAmount, &order.Status, &order.ShippingAddress, &order.PaymentMethod, &order.PaymentStatus, &order.ChapTransactionID, &order.ChapPaymentURL, &order.CreatedAt, &order.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return order, nil
}

func (r *orderRepository) FindByUserID(ctx context.Context, userID int, page, limit int) ([]*models.Order, error) {
	query := "SELECT id, uuid, user_id, total_amount, status, shipping_address, payment_method, payment_status, chap_transaction_id, chap_payment_url, created_at, updated_at FROM orders WHERE user_id = ? LIMIT ? OFFSET ?"
	rows, err := r.DB.QueryContext(ctx, query, userID, limit, (page-1)*limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := []*models.Order{}
	for rows.Next() {
		order := &models.Order{}
		err := rows.Scan(&order.ID, &order.UUID, &order.UserID, &order.TotalAmount, &order.Status, &order.ShippingAddress, &order.PaymentMethod, &order.PaymentStatus, &order.ChapTransactionID, &order.ChapPaymentURL, &order.CreatedAt, &order.UpdatedAt)
		if err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}
	return orders, nil
}

func (r *orderRepository) UpdateStatus(ctx context.Context, orderID int, status, paymentStatus string) error {
	query := "UPDATE orders SET status = ?, payment_status = ? WHERE id = ?"
	_, err := r.DB.ExecContext(ctx, query, status, paymentStatus, orderID)
	return err
}

func (r *orderRepository) UpdatePaymentInfo(ctx context.Context, orderID int, chapTransactionID, chapPaymentURL string) error {
	query := "UPDATE orders SET chap_transaction_id = ?, chap_payment_url = ? WHERE id = ?"
	_, err := r.DB.ExecContext(ctx, query, chapTransactionID, chapPaymentURL, orderID)
	return err
}

func (r *orderRepository) CreateOrderItem(ctx context.Context, item *models.OrderItem) error {
	query := "INSERT INTO order_items (order_id, product_id, quantity, price, subtotal) VALUES (?, ?, ?, ?, ?)"
	_, err := r.DB.ExecContext(ctx, query, item.OrderID, item.ProductID, item.Quantity, item.Price, item.Subtotal)
	return err
}

func (r *orderRepository) GetOrderItems(ctx context.Context, orderID int) ([]*models.OrderItem, error) {
	query := "SELECT id, order_id, product_id, quantity, price, subtotal FROM order_items WHERE order_id = ?"
	rows, err := r.DB.QueryContext(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []*models.OrderItem{}
	for rows.Next() {
		item := &models.OrderItem{}
		err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.Quantity, &item.Price, &item.Subtotal)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

// paymentRepository implements the PaymentRepository interface.
type paymentRepository struct {
	*dbRepo
}

// NewPaymentRepository creates a new payment repository.
func NewPaymentRepository(repo *dbRepo) PaymentRepository {
	return &paymentRepository{dbRepo: repo}
}

func (r *paymentRepository) CreateTransaction(ctx context.Context, transaction *models.PaymentTransaction) error {
	query := "INSERT INTO payment_transactions (uuid, order_id, transaction_id, amount, currency, status, payment_gateway, metadata) VALUES (?, ?, ?, ?, ?, ?, ?, ?)"
	_, err := r.DB.ExecContext(ctx, query, transaction.UUID, transaction.OrderID, transaction.TransactionID, transaction.Amount, transaction.Currency, transaction.Status, transaction.PaymentGateway, transaction.Metadata)
	return err
}

func (r *paymentRepository) FindTransactionByID(ctx context.Context, id int) (*models.PaymentTransaction, error) {
	query := "SELECT id, uuid, order_id, transaction_id, amount, currency, status, payment_gateway, metadata, created_at, updated_at FROM payment_transactions WHERE id = ?"
	row := r.DB.QueryRowContext(ctx, query, id)
	transaction := &models.PaymentTransaction{}
	err := row.Scan(&transaction.ID, &transaction.UUID, &transaction.OrderID, &transaction.TransactionID, &transaction.Amount, &transaction.Currency, &transaction.Status, &transaction.PaymentGateway, &transaction.Metadata, &transaction.CreatedAt, &transaction.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return transaction, nil
}

func (r *paymentRepository) FindTransactionByTransactionID(ctx context.Context, transactionID string) (*models.PaymentTransaction, error) {
	query := "SELECT id, uuid, order_id, transaction_id, amount, currency, status, payment_gateway, metadata, created_at, updated_at FROM payment_transactions WHERE transaction_id = ?"
	row := r.DB.QueryRowContext(ctx, query, transactionID)
	transaction := &models.PaymentTransaction{}
	err := row.Scan(&transaction.ID, &transaction.UUID, &transaction.OrderID, &transaction.TransactionID, &transaction.Amount, &transaction.Currency, &transaction.Status, &transaction.PaymentGateway, &transaction.Metadata, &transaction.CreatedAt, &transaction.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return transaction, nil
}

func (r *paymentRepository) UpdateTransactionStatus(ctx context.Context, transactionID, status string, metadata string) error {
	query := "UPDATE payment_transactions SET status = ?, metadata = ? WHERE transaction_id = ?"
	_, err := r.DB.ExecContext(ctx, query, status, metadata, transactionID)
	return err
}
