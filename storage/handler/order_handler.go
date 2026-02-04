package handler

import (
	"encoding/json"
	"fmt"
	"hot-coffee/internal/service"
	"hot-coffee/models"
	"hot-coffee/utils"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

type OrderHandler struct {
	orderService service.OrderService
}

func NewOrderHandler(orderService service.OrderService) *OrderHandler {
	return &OrderHandler{orderService: orderService}
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var order models.Order
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		slog.Error("Failed to decode order", "error", err)
		utils.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	order.ID = fmt.Sprintf("order%d", time.Now().Unix())
	order.Status = "open"
	order.CreatedAt = time.Now().Format(time.RFC3339)

	if err := h.orderService.CreateOrder(&order); err != nil {
		slog.Error("Failed to create order", "error", err)
		utils.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}

	slog.Info("Order created", "orderID", order.ID)
	utils.RespondJSON(w, http.StatusCreated, order)
}

func (h *OrderHandler) GetOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := h.orderService.GetAllOrders()
	if err != nil {
		slog.Error("Failed to get orders", "error", err)
		utils.RespondError(w, http.StatusInternalServerError, "Failed to retrieve orders")
		return
	}
	utils.RespondJSON(w, http.StatusOK, orders)
}

func (h *OrderHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	id := utils.ExtractID(r.URL.Path, "/orders/")
	order, err := h.orderService.GetOrderByID(id)
	if err != nil {
		slog.Error("Failed to get order", "orderID", id, "error", err)
		utils.RespondError(w, http.StatusInternalServerError, "Failed to retrieve order")
		return
	}
	if order == nil {
		utils.RespondError(w, http.StatusNotFound, "Order not found")
		return
	}
	utils.RespondJSON(w, http.StatusOK, order)
}

func (h *OrderHandler) UpdateOrder(w http.ResponseWriter, r *http.Request) {
	id := utils.ExtractID(r.URL.Path, "/orders/")
	var order models.Order
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	order.ID = id

	if err := h.orderService.UpdateOrder(&order); err != nil {
		slog.Error("Failed to update order", "orderID", id, "error", err)
		utils.RespondError(w, http.StatusInternalServerError, "Failed to update order")
		return
	}

	slog.Info("Order updated", "orderID", id)
	utils.RespondJSON(w, http.StatusOK, order)
}

func (h *OrderHandler) DeleteOrder(w http.ResponseWriter, r *http.Request) {
	id := utils.ExtractID(r.URL.Path, "/orders/")
	if err := h.orderService.DeleteOrder(id); err != nil {
		slog.Error("Failed to delete order", "orderID", id, "error", err)
		utils.RespondError(w, http.StatusInternalServerError, "Failed to delete order")
		return
	}

	slog.Info("Order deleted", "orderID", id)
	w.WriteHeader(http.StatusNoContent)
}

func (h *OrderHandler) CloseOrder(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	id := strings.TrimSuffix(strings.TrimPrefix(path, "/orders/"), "/close")

	if id == "" {
		utils.RespondError(w, http.StatusBadRequest, "Order ID is required")
		return
	}

	if err := h.orderService.CloseOrder(id); err != nil {
		slog.Error("Failed to close order", "orderID", id, "error", err)

		errMsg := err.Error()

		// 404 - Не найдено
		if strings.Contains(errMsg, "not found") {
			utils.RespondError(w, http.StatusNotFound, errMsg)
			return
		}

		// 400 - Ошибка клиента
		if strings.Contains(errMsg, "already closed") ||
			strings.Contains(errMsg, "insufficient") ||
			strings.Contains(errMsg, "does not exist") {
			utils.RespondError(w, http.StatusBadRequest, errMsg)
			return
		}

		// 500 - Ошибка сервера (все остальное)
		utils.RespondError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	slog.Info("Order closed", "orderID", id)
	utils.RespondJSON(w, http.StatusOK, map[string]string{"message": "Order closed successfully"})
}

