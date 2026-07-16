package services

import (
	"errors"

	"ecommerce-api/models"
	"ecommerce-api/repositories"
)

type CartService struct {
	cartRepo    *repositories.CartRepository
	productRepo *repositories.ProductRepository
}

func NewCartService() *CartService {
	return &CartService{
		cartRepo:    repositories.NewCartRepository(),
		productRepo: repositories.NewProductRepository(),
	}
}

// Add Item To Cart
func (s *CartService) Add(item *models.CartItem) error {

	if item.Quantity <= 0 {
		return errors.New("quantity must be greater than zero")
	}

	product, err := s.productRepo.GetByID(item.ProductID)
	if err != nil {
		return err
	}

	if product == nil {
		return errors.New("product not found")
	}

	if item.Quantity > product.Stock {
		return errors.New("not enough stock available")
	}

	return s.cartRepo.Add(item)
}

// View Cart
func (s *CartService) GetUserCart(userID int) ([]models.CartItem, error) {
	return s.cartRepo.GetByUserID(userID)
}

// Update Quantity
func (s *CartService) UpdateQuantity(id, quantity int) error {

	if quantity <= 0 {
		return errors.New("quantity must be greater than zero")
	}

	return s.cartRepo.UpdateQuantity(id, quantity)
}

// Remove Item
func (s *CartService) Remove(id int) error {
	return s.cartRepo.Remove(id)
}