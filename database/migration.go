package database

import "log"

func Migrate() {

	// =========================
	// Users Table
	// =========================
	userTable := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		name VARCHAR(100) NOT NULL,
		email VARCHAR(100) UNIQUE NOT NULL,
		password TEXT NOT NULL,
		role VARCHAR(20) DEFAULT 'customer',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err := DB.Exec(userTable)
	if err != nil {
		log.Fatal("Failed to migrate users table:", err)
	}

	log.Println("✅ Users table ready")

	// =========================
	// Products Table
	// =========================
	productTable := `
	CREATE TABLE IF NOT EXISTS products (
		id SERIAL PRIMARY KEY,
		name VARCHAR(150) NOT NULL,
		description TEXT,
		price DECIMAL(10,2) NOT NULL,
		stock INT NOT NULL,
		category VARCHAR(100),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err = DB.Exec(productTable)
	if err != nil {
		log.Fatal("Failed to migrate products table:", err)
	}

	log.Println("✅ Products table ready")

	// =========================
	// Cart Table
	// =========================
	cartTable := `
	CREATE TABLE IF NOT EXISTS cart_items (
		id SERIAL PRIMARY KEY,
		user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		product_id INT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
		quantity INT NOT NULL DEFAULT 1,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err = DB.Exec(cartTable)
	if err != nil {
		log.Fatal("Failed to migrate cart_items table:", err)
	}

	log.Println("✅ Cart table ready")

	// =========================
	// Orders Table
	// =========================
	orderTable := `
	CREATE TABLE IF NOT EXISTS orders (
		id SERIAL PRIMARY KEY,
		user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		total_amount DECIMAL(10,2) NOT NULL,
		status VARCHAR(30) DEFAULT 'Pending',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err = DB.Exec(orderTable)
	if err != nil {
		log.Fatal("Failed to migrate orders table:", err)
	}

	log.Println("✅ Orders table ready")

	// =========================
	// Order Items Table
	// =========================
	orderItemTable := `
	CREATE TABLE IF NOT EXISTS order_items (
		id SERIAL PRIMARY KEY,
		order_id INT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
		product_id INT NOT NULL REFERENCES products(id),
		quantity INT NOT NULL,
		price DECIMAL(10,2) NOT NULL
	);
	`

	_, err = DB.Exec(orderItemTable)
	if err != nil {
		log.Fatal("Failed to migrate order_items table:", err)
	}

	log.Println("✅ Order Items table ready")
}