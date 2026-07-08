package routes

import (
	"net/http"

	"ecommerce-api/handlers"
	"ecommerce-api/middleware"

	"github.com/gorilla/mux"
)

func RegisterAuthRoutes(router *mux.Router) {

	authHandler := handlers.NewAuthHandler()

	router.HandleFunc("/api/register", authHandler.Register).Methods("POST")

	router.HandleFunc("/api/login", authHandler.Login).Methods("POST")

	router.Handle(
		"/api/profile",
		middleware.JWTMiddleware(
			http.HandlerFunc(authHandler.Profile),
		),
	).Methods("GET")
}