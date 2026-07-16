package routes

import (
	"net/http"

	"ecommerce-api/handlers"
	"ecommerce-api/middleware"

	"github.com/gorilla/mux"
)

func RegisterOrderRoutes(router *mux.Router) {

	orderHandler := handlers.NewOrderHandler()

	// ==========================
	// CUSTOMER ROUTES
	// ==========================

	// Checkout
	router.Handle(
		"/api/orders/checkout",
		middleware.JWTMiddleware(
			http.HandlerFunc(orderHandler.Checkout),
		),
	).Methods("POST")

	// View My Orders
	router.Handle(
		"/api/orders",
		middleware.JWTMiddleware(
			http.HandlerFunc(orderHandler.GetMyOrders),
		),
	).Methods("GET")

	// ==========================
	// ADMIN ROUTES
	// ==========================

	// View All Orders
	router.Handle(
		"/api/admin/orders",
		middleware.JWTMiddleware(
			middleware.AdminOnly(
				http.HandlerFunc(orderHandler.GetAllOrders),
			),
		),
	).Methods("GET")

	// Update Order Status
	router.Handle(
		"/api/admin/orders/{id}",
		middleware.JWTMiddleware(
			middleware.AdminOnly(
				http.HandlerFunc(orderHandler.UpdateOrderStatus),
			),
		),
	).Methods("PATCH")
}