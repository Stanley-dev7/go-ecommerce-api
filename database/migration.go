package database

import "log"

func Migrate() {

	// =========================
	// USERS TABLE
	// =========================
	usersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		name VARCHAR(100) NOT NULL,
		email VARCHAR(100) UNIQUE NOT NULL,
		password TEXT NOT NULL,
		role VARCHAR(20) DEFAULT 'customer',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err := DB.Exec(usersTable)
	if err != nil {
		log.Fatal("Failed to migrate users table:", err)
	}

	log.Println("✅ Users table ready")

	// =========================
	// PRODUCTS TABLE
	// =========================
	productsTable := `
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

	_, err = DB.Exec(productsTable)
	if err != nil {
		log.Fatal("Failed to migrate products table:", err)
	}

	log.Println("✅ Products table ready")
}