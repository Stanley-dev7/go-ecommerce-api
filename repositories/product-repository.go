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