package cartservice

import (
	"context"
	"database/sql"
	"e-commerce/internal/models"
	"e-commerce/internal/repository"
)

type cartService struct {
	cartRepo    repository.CartRepository
	productRepo repository.ProductRepository
}

func NewCartService(cartRepo repository.CartRepository, productRepo repository.ProductRepository) CartService {
	return &cartService{cartRepo: cartRepo, productRepo: productRepo}
}

func (c *cartService) AddToCart(ctx context.Context, userID int, productUUID string, quantity int) error {
	product, err := c.productRepo.FindByUUID(ctx, productUUID)
	if err != nil {
		return err
	}

	cartItem, err := c.cartRepo.GetCartItem(ctx, userID, product.ID)
	if err != nil {
		if err == sql.ErrNoRows {
			// Item does not exist, add it
			cart := &models.Cart{
				UUID:      models.GenerateUUID(),
				UserID:    userID,
				ProductID: product.ID,
				Quantity:  quantity,
			}
			return c.cartRepo.AddItem(ctx, cart)
		}
		return err
	}

	// Item exists, update quantity
	cartItem.Quantity += quantity
	return c.cartRepo.UpdateItem(ctx, cartItem)
}

func (c *cartService) UpdateCartItem(ctx context.Context, userID int, productUUID string, quantity int) error {
	product, err := c.productRepo.FindByUUID(ctx, productUUID)
	if err != nil {
		return err
	}

	cart := &models.Cart{
		UserID:    userID,
		ProductID: product.ID,
		Quantity:  quantity,
	}
	return c.cartRepo.UpdateItem(ctx, cart)
}

func (c *cartService) RemoveFromCart(ctx context.Context, userID int, productUUID string) error {
	product, err := c.productRepo.FindByUUID(ctx, productUUID)
	if err != nil {
		return err
	}
	return c.cartRepo.RemoveItem(ctx, userID, product.ID)
}

func (c *cartService) ClearCart(ctx context.Context, userID int) error {
	return c.cartRepo.ClearCart(ctx, userID)
}

func (c *cartService) GetCart(ctx context.Context, userID int) ([]*models.Cart, error) {
	cartItems, err := c.cartRepo.GetUserCart(ctx, userID)
	if err != nil {
		return nil, err
	}

	for _, item := range cartItems {
		product, err := c.productRepo.FindByID(ctx, item.ProductID)
		if err != nil {
			return nil, err
		}
		item.Product = product
	}

	return cartItems, nil
}
