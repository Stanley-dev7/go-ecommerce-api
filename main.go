package main

import (
	"fmt"
	"log"
	"net/http"

	"ecommerce-api/config"
	"ecommerce-api/database"
	"ecommerce-api/routes"

	"github.com/gorilla/mux"
)

func main() {

	fmt.Println("🚀 Starting Ecommerce API...")

	// Load Environment Variables
	config.LoadConfig()

	// Connect Database
	database.Connect()

	// Run Migrations
	database.Migrate()

	router := mux.NewRouter()

	// Register Routes
	routes.RegisterAuthRoutes(router)
	routes.RegisterProductRoutes(router)
	routes.RegisterCartRoutes(router)
	routes.RegisterOrderRoutes(router)

	// Health Check
	router.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Ecommerce API is running 🚀"))
	}).Methods("GET")

	fmt.Println("🚀 Server running on http://localhost:8080")

	log.Fatal(http.ListenAndServe(":8080", router))
}