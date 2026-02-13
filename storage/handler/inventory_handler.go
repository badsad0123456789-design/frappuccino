package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"cofe/internal/models"
	"cofe/storage/service"
	"cofe/storage/utils"
)

type InventoryHandler struct {
	inventoryService service.InventoryService
}

func NewInventoryHandler(inventoryService service.InventoryService) *InventoryHandler {
	return &InventoryHandler{inventoryService: inventoryService}
}

// CreateInventoryItem - POST /inventory
func (h *InventoryHandler) CreateInventoryItem(w http.ResponseWriter, r *http.Request) {
	var item models.Inventory
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.inventoryService.CreateInventoryItem(&item); err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusCreated, item)
}

// GetInventoryItems - GET /inventory
func (h *InventoryHandler) GetInventoryItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.inventoryService.GetAllInventory()
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to retrieve inventory")
		return
	}
	utils.RespondJSON(w, http.StatusOK, items)
}

// GetInventoryItem - GET /inventory/{id}
func (h *InventoryHandler) GetInventoryItem(w http.ResponseWriter, r *http.Request) {
	// Конвертируем ID в int, так как в init.sql это SERIAL
	idStr := utils.ExtractID(r.URL.Path, "/inventory/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	item, err := h.inventoryService.GetInventoryByID(id)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to retrieve item")
		return
	}
	if item == nil {
		utils.RespondError(w, http.StatusNotFound, "Item not found")
		return
	}

	utils.RespondJSON(w, http.StatusOK, item)
}

// UpdateInventoryItem - PUT /inventory/{id}
func (h *InventoryHandler) UpdateInventoryItem(w http.ResponseWriter, r *http.Request) {
	idStr := utils.ExtractID(r.URL.Path, "/inventory/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	var item models.Inventory
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.inventoryService.UpdateInventory(id, &item); err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusOK, item)
}

// DeleteInventoryItem - DELETE /inventory/{id}
func (h *InventoryHandler) DeleteInventoryItem(w http.ResponseWriter, r *http.Request) {
	idStr := utils.ExtractID(r.URL.Path, "/inventory/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	if err := h.inventoryService.DeleteInventory(id); err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetLeftovers - GET /inventory/getLeftOvers
func (h *InventoryHandler) GetLeftovers(w http.ResponseWriter, r *http.Request) {
	sortBy := r.URL.Query().Get("sortBy")
	pageStr := r.URL.Query().Get("page")
	pageSizeStr := r.URL.Query().Get("pageSize")

	page, _ := strconv.Atoi(pageStr)
	pageSize, _ := strconv.Atoi(pageSizeStr)

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	response, err := h.inventoryService.GetLeftovers(sortBy, page, pageSize)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to get leftovers")
		return
	}

	utils.RespondJSON(w, http.StatusOK, response)
}

// HandleInventory - основной маршрутизатор для пути /inventory
func (h *InventoryHandler) HandleInventory(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		// Проверяем, не является ли это запросом остатков (если путь совпадает)
		// В стандартном http.ServeMux /inventory/getLeftOvers может попасть сюда
		if r.URL.Path == "/inventory/getLeftOvers" {
			h.GetLeftovers(w, r)
			return
		}
		h.GetInventoryItems(w, r)
	case http.MethodPost:
		h.CreateInventoryItem(w, r)
	default:
		utils.RespondError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// HandleInventoryByID - маршрутизатор для путей /inventory/{id}
func (h *InventoryHandler) HandleInventoryByID(w http.ResponseWriter, r *http.Request) {
	// Если путь /inventory/getLeftOvers попал сюда через роутинг по префиксу
	if r.URL.Path == "/inventory/getLeftOvers" {
		if r.Method == http.MethodGet {
			h.GetLeftovers(w, r)
		} else {
			utils.RespondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.GetInventoryItem(w, r)
	case http.MethodPut:
		h.UpdateInventoryItem(w, r)
	case http.MethodDelete:
		h.DeleteInventoryItem(w, r)
	default:
		utils.RespondError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}
