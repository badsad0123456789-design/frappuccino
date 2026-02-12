package handler

import (
	"encoding/json"
	"hot-coffee/internal/service"
	"hot-coffee/utils"
	"log/slog"
	"net/http"
	"strconv"

	"hot-coffee/internal/models" // Проверь название модуля в go.mod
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
		slog.Error("Failed to create inventory item", "error", err)
		utils.RespondError(w, http.StatusInternalServerError, "Failed to create item")
		return
	}

	utils.RespondJSON(w, http.StatusCreated, item)
}

// GetInventoryItems - GET /inventory
func (h *InventoryHandler) GetInventoryItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.inventoryService.GetAllInventory()
	if err != nil {
		slog.Error("Failed to get inventory", "error", err)
		utils.RespondError(w, http.StatusInternalServerError, "Internal error")
		return
	}
	utils.RespondJSON(w, http.StatusOK, items)
}

// GetInventoryItem - GET /inventory/{id}
func (h *InventoryHandler) GetInventoryItem(w http.ResponseWriter, r *http.Request) {
	// Важно: в базе ID - это INT. Конвертируем строку из URL
	idStr := utils.ExtractID(r.URL.Path, "/inventory/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	item, err := h.inventoryService.GetInventoryByID(id)
	if err != nil {
		slog.Error("Failed to get item", "id", id, "error", err)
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
		utils.RespondError(w, http.StatusBadRequest, "Invalid body")
		return
	}

	if err := h.inventoryService.UpdateInventory(id, &item); err != nil {
		slog.Error("Update failed", "id", id, "error", err)
		utils.RespondError(w, http.StatusInternalServerError, "Update failed")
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
		slog.Error("Delete failed", "id", id, "error", err)
		utils.RespondError(w, http.StatusInternalServerError, "Delete failed")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
