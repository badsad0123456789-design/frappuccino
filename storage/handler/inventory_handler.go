package handler

import (
	"encoding/json"
	"hot-coffee/internal/service"
	"hot-coffee/models"
	"hot-coffee/utils"
	"log/slog"
	"net/http"
)

type InventoryHandler struct {
	inventoryService service.InventoryService
}

func NewInventoryHandler(inventoryService service.InventoryService) *InventoryHandler {
	return &InventoryHandler{inventoryService: inventoryService}
}

func (h *InventoryHandler) CreateInventoryItem(w http.ResponseWriter, r *http.Request) {
	var item models.InventoryItem
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.inventoryService.CreateInventoryItem(&item); err != nil {
		slog.Error("Failed to create inventory item", "error", err)
		utils.RespondError(w, http.StatusInternalServerError, "Failed to create inventory item")
		return
	}

	slog.Info("Inventory item created", "itemID", item.IngredientID)
	utils.RespondJSON(w, http.StatusCreated, item)
}

func (h *InventoryHandler) GetInventoryItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.inventoryService.GetAllInventoryItems()
	if err != nil {
		slog.Error("Failed to get inventory items", "error", err)
		utils.RespondError(w, http.StatusInternalServerError, "Failed to retrieve inventory items")
		return
	}
	utils.RespondJSON(w, http.StatusOK, items)
}

func (h *InventoryHandler) GetInventoryItem(w http.ResponseWriter, r *http.Request) {
	id := utils.ExtractID(r.URL.Path, "/inventory/")
	item, err := h.inventoryService.GetInventoryItemByID(id)
	if err != nil {
		slog.Error("Failed to get inventory item", "itemID", id, "error", err)
		utils.RespondError(w, http.StatusInternalServerError, "Failed to retrieve inventory item")
		return
	}
	if item == nil {
		utils.RespondError(w, http.StatusNotFound, "Inventory item not found")
		return
	}
	utils.RespondJSON(w, http.StatusOK, item)
}

func (h *InventoryHandler) UpdateInventoryItem(w http.ResponseWriter, r *http.Request) {
	id := utils.ExtractID(r.URL.Path, "/inventory/")
	var item models.InventoryItem
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	item.IngredientID = id

	if err := h.inventoryService.UpdateInventoryItem(&item); err != nil {
		slog.Error("Failed to update inventory item", "itemID", id, "error", err)
		utils.RespondError(w, http.StatusInternalServerError, "Failed to update inventory item")
		return
	}

	slog.Info("Inventory item updated", "itemID", id)
	utils.RespondJSON(w, http.StatusOK, item)
}

func (h *InventoryHandler) DeleteInventoryItem(w http.ResponseWriter, r *http.Request) {
	id := utils.ExtractID(r.URL.Path, "/inventory/")
	if err := h.inventoryService.DeleteInventoryItem(id); err != nil {
		slog.Error("Failed to delete inventory item", "itemID", id, "error", err)
		utils.RespondError(w, http.StatusInternalServerError, "Failed to delete inventory item")
		return
	}

	slog.Info("Inventory item deleted", "itemID", id)
	w.WriteHeader(http.StatusNoContent)
}
