package handler

import (
	"cofe/internal/models"
	"cofe/storage/service"
	"encoding/json"
	"net/http"
	"strconv"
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
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.inventoryService.CreateInventoryItem(&item); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, item)
}

// GetInventoryItems - GET /inventory
func (h *InventoryHandler) GetInventoryItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.inventoryService.GetAllInventory()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to retrieve inventory")
		return
	}
	respondJSON(w, http.StatusOK, items)
}

// GetInventoryItem - GET /inventory/{id}
func (h *InventoryHandler) GetInventoryItem(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/inventory/")
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	item, err := h.inventoryService.GetInventoryByID(id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to retrieve item")
		return
	}
	if item == nil {
		respondError(w, http.StatusNotFound, "Item not found")
		return
	}

	respondJSON(w, http.StatusOK, item)
}

// UpdateInventoryItem - PUT /inventory/{id}
func (h *InventoryHandler) UpdateInventoryItem(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/inventory/")
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	var item models.Inventory
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.inventoryService.UpdateInventory(id, &item); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, item)
}

// DeleteInventoryItem - DELETE /inventory/{id}
func (h *InventoryHandler) DeleteInventoryItem(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/inventory/")
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	if err := h.inventoryService.DeleteInventory(id); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetLeftovers - GET /inventory/getLeftOvers
func (h *InventoryHandler) GetLeftovers(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	sortBy := r.URL.Query().Get("sortBy")
	pageStr := r.URL.Query().Get("page")
	pageSizeStr := r.URL.Query().Get("pageSize")

	page, _ := strconv.Atoi(pageStr)
	pageSize, _ := strconv.Atoi(pageSizeStr)

	// Defaults
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	response, err := h.inventoryService.GetLeftovers(sortBy, page, pageSize)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to get leftovers")
		return
	}

	respondJSON(w, http.StatusOK, response)
}

// HandleInventory - router для /inventory
func (h *InventoryHandler) HandleInventory(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.GetInventoryItems(w, r)
	case http.MethodPost:
		h.CreateInventoryItem(w, r)
	default:
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// HandleInventoryByID - router для /inventory/{id}
func (h *InventoryHandler) HandleInventoryByID(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.GetInventoryItem(w, r)
	case http.MethodPut:
		h.UpdateInventoryItem(w, r)
	case http.MethodDelete:
		h.DeleteInventoryItem(w, r)
	default:
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}
