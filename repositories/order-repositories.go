package repositories

import (
	"database/sql"

	"ecommerce-api/database"
	"ecommerce-api/models"
)

type OrderRepository struct{}

func NewOrderRepository() *OrderRepository {
	return &OrderRepository{}
}

// CheckoutTransaction performs the complete checkout process
// inside a single database transaction.
func (r *OrderRepository) CheckoutTransaction(order *models.Order, cartItems []models.CartItem) error {

	tx, err := database.DB.Begin()
	if err != nil {
		return err
	}

	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// Create Order
	query := `
	INSERT INTO orders (user_id, total_amount, status)
	VALUES ($1,$2,$3)
	RETURNING id, created_at
	`

	err = tx.QueryRow(
		query,
		order.UserID,
		order.TotalAmount,
		order.Status,
	).Scan(
		&order.ID,
		&order.CreatedAt,
	)

	if err != nil {
		return err
	}

	// Create every order item
	for _, cartItem := range cartItems {

		itemQuery := `
		INSERT INTO order_items
		(order_id, product_id, quantity, price)
		VALUES ($1,$2,$3,$4)
		`

		_, err = tx.Exec(
			itemQuery,
			order.ID,
			cartItem.ProductID,
			cartItem.Quantity,
			cartItem.Price,
		)

		if err != nil {
			return err
		}

		// Reduce Product Stock
		_, err = tx.Exec(`
			UPDATE products
			SET stock = stock - $1
			WHERE id = $2
		`,
			cartItem.Quantity,
			cartItem.ProductID,
		)

		if err != nil {
			return err
		}
	}

	// Clear User Cart
	_, err = tx.Exec(`
	DELETE FROM cart_items
	WHERE user_id = $1
	`,
		order.UserID,
	)

	if err != nil {
		return err
	}

	err = tx.Commit()
	if err != nil {
		return err
	}

	return nil
}

// View Orders
func (r *OrderRepository) GetOrdersByUser(userID int) ([]models.Order, error) {

	query := `
	SELECT id, user_id, total_amount, status, created_at
	FROM orders
	WHERE user_id=$1
	ORDER BY created_at DESC
	`

	rows, err := database.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []models.Order

	for rows.Next() {

		var order models.Order

		err := rows.Scan(
			&order.ID,
			&order.UserID,
			&order.TotalAmount,
			&order.Status,
			&order.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		orders = append(orders, order)
	}

	return orders, nil
}

// Optional helper if you need it later
func (r *OrderRepository) GetByID(id int) (*models.Order, error) {

	query := `
	SELECT id, user_id, total_amount, status, created_at
	FROM orders
	WHERE id=$1
	`

	var order models.Order

	err := database.DB.QueryRow(query, id).Scan(
		&order.ID,
		&order.UserID,
		&order.TotalAmount,
		&order.Status,
		&order.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return &order, err
}
// Get All Orders (Admin)
func (r *OrderRepository) GetAllOrders() ([]models.Order, error) {

	query := `
	SELECT id, user_id, total_amount, status, created_at
	FROM orders
	ORDER BY created_at DESC
	`

	rows, err := database.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []models.Order

	for rows.Next() {

		var order models.Order

		err := rows.Scan(
			&order.ID,
			&order.UserID,
			&order.TotalAmount,
			&order.Status,
			&order.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		orders = append(orders, order)
	}

	return orders, nil
}
// Check if Order Exists
func (r *OrderRepository) OrderExists(id int) (bool, error) {

	query := `
	SELECT EXISTS(
		SELECT 1
		FROM orders
		WHERE id = $1
	)
	`

	var exists bool

	err := database.DB.QueryRow(query, id).Scan(&exists)

	return exists, err
}

// Update Order Status
func (r *OrderRepository) UpdateStatus(id int, status string) error {

	query := `
	UPDATE orders
	SET status = $1
	WHERE id = $2
	`

	_, err := database.DB.Exec(
		query,
		status,
		id,
	)

	return err
}