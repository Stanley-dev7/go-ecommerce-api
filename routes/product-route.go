package routes

import (
	"net/http"

	"ecommerce-api/handlers"
	"ecommerce-api/middleware"

	"github.com/gorilla/mux"
)

func RegisterProductRoutes(router *mux.Router) {

	productHandler := handlers.NewProductHandler()

	// Public Routes
	router.HandleFunc("/api/products", productHandler.GetAll).Methods("GET")
	router.HandleFunc("/api/products/{id}", productHandler.GetByID).Methods("GET")

	// Admin Only Routes

	router.Handle(
		"/api/products",
		middleware.JWTMiddleware(
			middleware.AdminOnly(
				http.HandlerFunc(productHandler.Create),
			),
		),
	).Methods("POST")

	router.Handle(
		"/api/products/{id}",
		middleware.JWTMiddleware(
			middleware.AdminOnly(
				http.HandlerFunc(productHandler.Update),
			),
		),
	).Methods("PUT")

	router.Handle(
		"/api/products/{id}",
		middleware.JWTMiddleware(
			middleware.AdminOnly(
				http.HandlerFunc(productHandler.Delete),
			),
		),
	).Methods("DELETE")
}