package database

import (
	"database/sql"
	"fmt"
	"log"

	"ecommerce-api/config"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func Connect() {
	connectionString := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		config.AppConfig.DBHost,
		config.AppConfig.DBPort,
		config.AppConfig.DBUser,
		config.AppConfig.DBPassword,
		config.AppConfig.DBName,
	)

	db, err := sql.Open("postgres", connectionString)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal("Database unreachable:", err)
	}

	DB = db

	fmt.Println("✅ PostgreSQL connected successfully")
}