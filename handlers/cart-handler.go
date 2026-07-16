package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"ecommerce-api/middleware"
	"ecommerce-api/models"
	"ecommerce-api/services"

	"github.com/gorilla/mux"
)

type CartHandler struct {
	cartService *services.CartService
}

func NewCartHandler() *CartHandler {
	return &CartHandler{
		cartService: services.NewCartService(),
	}
}

// Add Item To Cart
func (h *CartHandler) Add(w http.ResponseWriter, r *http.Request) {

	var item models.CartItem

	err := json.NewDecoder(r.Body).Decode(&item)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Get logged-in user ID from JWT
	userID := int(r.Context().Value(middleware.UserIDKey).(float64))
	item.UserID = userID

	err = h.cartService.Add(&item)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(item)
}

// View My Cart
func (h *CartHandler) GetMyCart(w http.ResponseWriter, r *http.Request) {

	userID := int(r.Context().Value(middleware.UserIDKey).(float64))

	items, err := h.cartService.GetUserCart(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(items)
}

// Update Quantity
func (h *CartHandler) UpdateQuantity(w http.ResponseWriter, r *http.Request) {

	params := mux.Vars(r)

	id, err := strconv.Atoi(params["id"])
	if err != nil {
		http.Error(w, "Invalid cart ID", http.StatusBadRequest)
		return
	}

	var request struct {
		Quantity int `json:"quantity"`
	}

	err = json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	err = h.cartService.UpdateQuantity(id, request.Quantity)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Cart updated successfully",
	})
}

// Remove Item
func (h *CartHandler) Remove(w http.ResponseWriter, r *http.Request) {

	params := mux.Vars(r)

	id, err := strconv.Atoi(params["id"])
	if err != nil {
		http.Error(w, "Invalid cart ID", http.StatusBadRequest)
		return
	}

	err = h.cartService.Remove(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Item removed from cart",
	})
}