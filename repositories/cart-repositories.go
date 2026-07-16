package repositories

import (
	"ecommerce-api/database"
	"ecommerce-api/models"
)

type CartRepository struct{}

func NewCartRepository() *CartRepository {
	return &CartRepository{}
}

// Add Item To Cart
func (r *CartRepository) Add(item *models.CartItem) error {

	query := `
	INSERT INTO cart_items (user_id, product_id, quantity)
	VALUES ($1, $2, $3)
	RETURNING id, created_at
	`

	return database.DB.QueryRow(
		query,
		item.UserID,
		item.ProductID,
		item.Quantity,
	).Scan(
		&item.ID,
		&item.CreatedAt,
	)
}

// Get User Cart
func (r *CartRepository) GetByUserID(userID int) ([]models.CartItem, error) {

	query := `
	SELECT
		c.id,
		c.user_id,
		c.product_id,
		p.name,
		p.price,
		c.quantity,
		c.created_at
	FROM cart_items c
	JOIN products p
	ON c.product_id = p.id
	WHERE c.user_id = $1
	ORDER BY c.created_at DESC
	`

	rows, err := database.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.CartItem

	for rows.Next() {

		var item models.CartItem

		err := rows.Scan(
			&item.ID,
			&item.UserID,
			&item.ProductID,
			&item.ProductName,
			&item.Price,
			&item.Quantity,
			&item.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		items = append(items, item)
	}

	return items, nil
}

// Update Quantity
func (r *CartRepository) UpdateQuantity(id, quantity int) error {

	query := `
	UPDATE cart_items
	SET quantity=$1
	WHERE id=$2
	`

	_, err := database.DB.Exec(query, quantity, id)

	return err
}

// Remove Item
func (r *CartRepository) Remove(id int) error {

	query := `
	DELETE FROM cart_items
	WHERE id=$1
	`

	_, err := database.DB.Exec(query, id)

	return err
}
// Clear User Cart
func (r *CartRepository) ClearCart(userID int) error {

	query := `
	DELETE FROM cart_items
	WHERE user_id = $1
	`

	_, err := database.DB.Exec(query, userID)

	return err
}