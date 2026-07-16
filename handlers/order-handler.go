package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"ecommerce-api/middleware"
	"ecommerce-api/services"
	"ecommerce-api/utils"

	"github.com/gorilla/mux"
)

type OrderHandler struct {
	orderService *services.OrderService
}

func NewOrderHandler() *OrderHandler {
	return &OrderHandler{
		orderService: services.NewOrderService(),
	}
}

// ===========================
// CUSTOMER
// ===========================

// Checkout
func (h *OrderHandler) Checkout(w http.ResponseWriter, r *http.Request) {

	userID := int(r.Context().Value(middleware.UserIDKey).(float64))

	order, err := h.orderService.Checkout(userID)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.SuccessResponse(
		w,
		http.StatusCreated,
		"Order created successfully",
		order,
	)
}

// View My Orders
func (h *OrderHandler) GetMyOrders(w http.ResponseWriter, r *http.Request) {

	userID := int(r.Context().Value(middleware.UserIDKey).(float64))

	orders, err := h.orderService.GetMyOrders(userID)
	if err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(
		w,
		http.StatusOK,
		"Orders retrieved successfully",
		orders,
	)
}

// ===========================
// ADMIN
// ===========================

// View All Orders
func (h *OrderHandler) GetAllOrders(w http.ResponseWriter, r *http.Request) {

	orders, err := h.orderService.GetAllOrders()
	if err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(
		w,
		http.StatusOK,
		"All orders retrieved successfully",
		orders,
	)
}

// Update Order Status
func (h *OrderHandler) UpdateOrderStatus(w http.ResponseWriter, r *http.Request) {

	params := mux.Vars(r)

	orderID, err := strconv.Atoi(params["id"])
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid order ID")
		return
	}

	var request struct {
		Status string `json:"status"`
	}

	err = json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	err = h.orderService.UpdateOrderStatus(orderID, request.Status)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.SuccessResponse(
		w,
		http.StatusOK,
		"Order status updated successfully",
		nil,
	)
}