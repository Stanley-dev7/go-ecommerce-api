package services

import (
	"errors"

	"ecommerce-api/models"
	"ecommerce-api/repositories"
)

type ProductService struct {
	productRepo *repositories.ProductRepository
}

func NewProductService() *ProductService {
	return &ProductService{
		productRepo: repositories.NewProductRepository(),
	}
}

// Create Product
func (s *ProductService) Create(product *models.Product) error {

	if product.Name == "" {
		return errors.New("product name is required")
	}

	if product.Price <= 0 {
		return errors.New("price must be greater than zero")
	}

	if product.Stock < 0 {
		return errors.New("stock cannot be negative")
	}

	return s.productRepo.Create(product)
}

// Get All Products
func (s *ProductService) GetAll() ([]models.Product, error) {
	return s.productRepo.GetAll()
}

// Get Product By ID
func (s *ProductService) GetByID(id int) (*models.Product, error) {

	product, err := s.productRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if product == nil {
		return nil, errors.New("product not found")
	}

	return product, nil
}