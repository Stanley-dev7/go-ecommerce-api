package services

import (
	"errors"

	"ecommerce-api/models"
	"ecommerce-api/repositories"
)

type OrderService struct {
	orderRepo *repositories.OrderRepository
	cartRepo  *repositories.CartRepository
}

func NewOrderService() *OrderService {
	return &OrderService{
		orderRepo: repositories.NewOrderRepository(),
		cartRepo:  repositories.NewCartRepository(),
	}
}

// Checkout
func (s *OrderService) Checkout(userID int) (*models.Order, error) {

	cartItems, err := s.cartRepo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}

	if len(cartItems) == 0 {
		return nil, errors.New("cart is empty")
	}

	var total float64

	for _, item := range cartItems {
		total += item.Price * float64(item.Quantity)
	}

	order := &models.Order{
		UserID:      userID,
		TotalAmount: total,
		Status:      "Pending",
	}

	err = s.orderRepo.CheckoutTransaction(order, cartItems)
	if err != nil {
		return nil, err
	}

	return order, nil
}

// View My Orders
func (s *OrderService) GetMyOrders(userID int) ([]models.Order, error) {
	return s.orderRepo.GetOrdersByUser(userID)
}

// ======================
// ADMIN
// ======================

// View All Orders
func (s *OrderService) GetAllOrders() ([]models.Order, error) {
	return s.orderRepo.GetAllOrders()
}

// Update Order Status
func (s *OrderService) UpdateOrderStatus(orderID int, status string) error {

	// Check order exists
	exists, err := s.orderRepo.OrderExists(orderID)
	if err != nil {
		return err
	}

	if !exists {
		return errors.New("order not found")
	}

	// Validate status
	switch status {

	case "Pending",
		"Processing",
		"Shipped",
		"Delivered":

	default:
		return errors.New("invalid order status")
	}

	return s.orderRepo.UpdateStatus(orderID, status)
}