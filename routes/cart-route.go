package routes

import (
	"net/http"

	"ecommerce-api/handlers"
	"ecommerce-api/middleware"

	"github.com/gorilla/mux"
)

func RegisterCartRoutes(router *mux.Router) {

	cartHandler := handlers.NewCartHandler()

	// Add Item To Cart
	router.Handle(
		"/api/cart",
		middleware.JWTMiddleware(
			http.HandlerFunc(cartHandler.Add),
		),
	).Methods("POST")

	// View My Cart
	router.Handle(
		"/api/cart",
		middleware.JWTMiddleware(
			http.HandlerFunc(cartHandler.GetMyCart),
		),
	).Methods("GET")

	// Update Cart Quantity
	router.Handle(
		"/api/cart/{id}",
		middleware.JWTMiddleware(
			http.HandlerFunc(cartHandler.UpdateQuantity),
		),
	).Methods("PUT")

	// Remove Item From Cart
	router.Handle(
		"/api/cart/{id}",
		middleware.JWTMiddleware(
			http.HandlerFunc(cartHandler.Remove),
		),
	).Methods("DELETE")
}