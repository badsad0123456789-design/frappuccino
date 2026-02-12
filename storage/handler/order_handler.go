package handler

import (
	"cofe/internal/models"
	"cofe/storage/service"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

type OrderHandler struct {
	orderService service.OrderService
}

func NewOrderHandler(orderService service.OrderService) *OrderHandler {
	return &OrderHandler{orderService: orderService}
}

// CreateOrder - POST /orders
func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var order models.Order
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.orderService.CreateOrder(&order); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, order)
}

// GetOrders - GET /orders
func (h *OrderHandler) GetOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := h.orderService.GetAllOrders()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to retrieve orders")
		return
	}
	respondJSON(w, http.StatusOK, orders)
}

// GetOrder - GET /orders/{id}
func (h *OrderHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/orders/")
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	order, err := h.orderService.GetOrderByID(id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to retrieve order")
		return
	}
	if order == nil {
		respondError(w, http.StatusNotFound, "Order not found")
		return
	}
	respondJSON(w, http.StatusOK, order)
}

// UpdateOrder - PUT /orders/{id}
func (h *OrderHandler) UpdateOrder(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/orders/")
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	var order models.Order
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.orderService.UpdateOrder(id, &order); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, order)
}

// DeleteOrder - DELETE /orders/{id}
func (h *OrderHandler) DeleteOrder(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/orders/")
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	if err := h.orderService.DeleteOrder(id); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// CloseOrder - POST /orders/{id}/close
func (h *OrderHandler) CloseOrder(w http.ResponseWriter, r *http.Request) {
	// Extract ID from path like "/orders/123/close"
	path := strings.TrimPrefix(r.URL.Path, "/orders/")
	path = strings.TrimSuffix(path, "/close")

	id, err := strconv.Atoi(path)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	if err := h.orderService.CloseOrder(id); err != nil {
		errMsg := err.Error()
		if strings.Contains(errMsg, "not found") {
			respondError(w, http.StatusNotFound, "Order not found")
		} else if strings.Contains(errMsg, "insufficient") || strings.Contains(errMsg, "Ошибка") {
			respondError(w, http.StatusBadRequest, errMsg)
		} else {
			respondError(w, http.StatusInternalServerError, "Failed to close order")
		}
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "Order closed successfully"})
}

// HandleOrders - router для /orders
func (h *OrderHandler) HandleOrders(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.GetOrders(w, r)
	case http.MethodPost:
		h.CreateOrder(w, r)
	default:
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// HandleOrderByID - router для /orders/{id}
func (h *OrderHandler) HandleOrderByID(w http.ResponseWriter, r *http.Request) {
	// Проверка на /orders/{id}/close
	if strings.HasSuffix(r.URL.Path, "/close") {
		if r.Method == http.MethodPost {
			h.CloseOrder(w, r)
		} else {
			respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}

	// Обычные операции с заказом
	switch r.Method {
	case http.MethodGet:
		h.GetOrder(w, r)
	case http.MethodPut:
		h.UpdateOrder(w, r)
	case http.MethodDelete:
		h.DeleteOrder(w, r)
	default:
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}
