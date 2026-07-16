package repositories

import (
	"database/sql"

	"ecommerce-api/database"
	"ecommerce-api/models"
)

type ProductRepository struct{}

func NewProductRepository() *ProductRepository {
	return &ProductRepository{}
}

// Create Product
func (r *ProductRepository) Create(product *models.Product) error {

	query := `
	INSERT INTO products
	(name, description, price, stock, category)
	VALUES ($1, $2, $3, $4, $5)
	RETURNING id, created_at
	`

	return database.DB.QueryRow(
		query,
		product.Name,
		product.Description,
		product.Price,
		product.Stock,
		product.Category,
	).Scan(
		&product.ID,
		&product.CreatedAt,
	)
}

// Get All Products
func (r *ProductRepository) GetAll() ([]models.Product, error) {

	query := `
	SELECT id, name, description, price, stock, category, created_at
	FROM products
	ORDER BY created_at DESC
	`

	rows, err := database.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.Product

	for rows.Next() {

		var product models.Product

		err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Description,
			&product.Price,
			&product.Stock,
			&product.Category,
			&product.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		products = append(products, product)
	}

	return products, nil
}

// Get Product By ID
func (r *ProductRepository) GetByID(id int) (*models.Product, error) {

	query := `
	SELECT id, name, description, price, stock, category, created_at
	FROM products
	WHERE id=$1
	`

	var product models.Product

	err := database.DB.QueryRow(query, id).Scan(
		&product.ID,
		&product.Name,
		&product.Description,
		&product.Price,
		&product.Stock,
		&product.Category,
		&product.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return &product, err
}

// Update Product
func (r *ProductRepository) Update(product *models.Product) error {

	query := `
	UPDATE products
	SET
		name=$1,
		description=$2,
		price=$3,
		stock=$4,
		category=$5
	WHERE id=$6
	`

	_, err := database.DB.Exec(
		query,
		product.Name,
		product.Description,
		product.Price,
		product.Stock,
		product.Category,
		product.ID,
	)

	return err
}

// Delete Product
func (r *ProductRepository) Delete(id int) error {

	query := `
	DELETE FROM products
	WHERE id=$1
	`

	_, err := database.DB.Exec(query, id)

	return err
}
// Reduce Stock
func (r *ProductRepository) ReduceStock(productID, quantity int) error {

	query := `
	UPDATE products
	SET stock = stock - $1
	WHERE id = $2
	`

	_, err := database.DB.Exec(
		query,
		quantity,
		productID,
	)

	return err
}