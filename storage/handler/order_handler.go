package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"cofe/internal/models"
	"cofe/storage/service"
	"cofe/storage/utils"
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
		utils.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// По умолчанию ставим статус open, если база не ставит сама
	order.Status = "open"

	if err := h.orderService.CreateOrder(&order); err != nil {
		utils.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusCreated, order)
}

// GetOrders - GET /orders
func (h *OrderHandler) GetOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := h.orderService.GetAllOrders()
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to retrieve orders")
		return
	}
	utils.RespondJSON(w, http.StatusOK, orders)
}

// GetOrder - GET /orders/{id}
func (h *OrderHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	idStr := utils.ExtractID(r.URL.Path, "/orders/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	order, err := h.orderService.GetOrderByID(id)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to retrieve order")
		return
	}
	if order == nil {
		utils.RespondError(w, http.StatusNotFound, "Order not found")
		return
	}
	utils.RespondJSON(w, http.StatusOK, order)
}

// UpdateOrder - PUT /orders/{id}
func (h *OrderHandler) UpdateOrder(w http.ResponseWriter, r *http.Request) {
	idStr := utils.ExtractID(r.URL.Path, "/orders/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	var order models.Order
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.orderService.UpdateOrder(id, &order); err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusOK, order)
}

// DeleteOrder - DELETE /orders/{id}
func (h *OrderHandler) DeleteOrder(w http.ResponseWriter, r *http.Request) {
	idStr := utils.ExtractID(r.URL.Path, "/orders/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	if err := h.orderService.DeleteOrder(id); err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// CloseOrder - POST /orders/{id}/close
func (h *OrderHandler) CloseOrder(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/orders/")
	path = strings.TrimSuffix(path, "/close")

	id, err := strconv.Atoi(path)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	if err := h.orderService.CloseOrder(id); err != nil {
		errMsg := err.Error()

		// Ловим специфичные ошибки из БД (через триггер)
		if strings.Contains(errMsg, "not found") {
			utils.RespondError(w, http.StatusNotFound, "Order not found")
		} else if strings.Contains(errMsg, "insufficient") || strings.Contains(errMsg, "Ошибка") {
			// Это вернет клиенту: "Ошибка: Недостаточно ингредиентов на складе..."
			utils.RespondError(w, http.StatusBadRequest, errMsg)
		} else {
			utils.RespondError(w, http.StatusInternalServerError, "Failed to close order")
		}
		return
	}

	utils.RespondJSON(w, http.StatusOK, map[string]string{"message": "Order closed successfully"})
}

// HandleOrders - маршрутизатор для /orders
func (h *OrderHandler) HandleOrders(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.GetOrders(w, r)
	case http.MethodPost:
		h.CreateOrder(w, r)
	default:
		utils.RespondError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// HandleOrderByID - маршрутизатор для /orders/{id}
func (h *OrderHandler) HandleOrderByID(w http.ResponseWriter, r *http.Request) {
	if strings.HasSuffix(r.URL.Path, "/close") {
		if r.Method == http.MethodPost {
			h.CloseOrder(w, r)
		} else {
			utils.RespondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.GetOrder(w, r)
	case http.MethodPut:
		h.UpdateOrder(w, r)
	case http.MethodDelete:
		h.DeleteOrder(w, r)
	default:
		utils.RespondError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}
