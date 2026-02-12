package handler

import (
	"encoding/json"
	"hot-coffee/internal/models"
	"hot-coffee/internal/service"
	"hot-coffee/utils"
	"log/slog"
	"net/http"
	"strconv"
)

type MenuHandler struct {
	menuService service.MenuService
}

func NewMenuHandler(menuService service.MenuService) *MenuHandler {
	return &MenuHandler{menuService: menuService}
}

// CreateMenuItem - POST /menu
func (h *MenuHandler) CreateMenuItem(w http.ResponseWriter, r *http.Request) {
	var item models.MenuItem
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.menuService.CreateMenuItem(&item); err != nil {
		slog.Error("Failed to create menu item", "error", err)
		utils.RespondError(w, http.StatusInternalServerError, "Failed to create menu item")
		return
	}

	slog.Info("Menu item created", "itemID", item.ID)
	utils.RespondJSON(w, http.StatusCreated, item)
}

// GetMenuItems - GET /menu
func (h *MenuHandler) GetMenuItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.menuService.GetAllMenuItems()
	if err != nil {
		slog.Error("Failed to get menu items", "error", err)
		utils.RespondError(w, http.StatusInternalServerError, "Failed to retrieve menu items")
		return
	}
	utils.RespondJSON(w, http.StatusOK, items)
}

// GetMenuItem - GET /menu/{id}
func (h *MenuHandler) GetMenuItem(w http.ResponseWriter, r *http.Request) {
	idStr := utils.ExtractID(r.URL.Path, "/menu/")
	id, err := strconv.Atoi(idStr) // Конвертируем string -> int
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	item, err := h.menuService.GetMenuItemByID(id)
	if err != nil {
		slog.Error("Failed to get menu item", "itemID", id, "error", err)
		utils.RespondError(w, http.StatusInternalServerError, "Failed to retrieve menu item")
		return
	}
	if item == nil {
		utils.RespondError(w, http.StatusNotFound, "Menu item not found")
		return
	}
	utils.RespondJSON(w, http.StatusOK, item)
}

// UpdateMenuItem - PUT /menu/{id}
func (h *MenuHandler) UpdateMenuItem(w http.ResponseWriter, r *http.Request) {
	idStr := utils.ExtractID(r.URL.Path, "/menu/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	var item models.MenuItem
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	item.ID = id // Присваиваем ID из URL структуре

	if err := h.menuService.UpdateMenuItem(&item); err != nil {
		slog.Error("Failed to update menu item", "itemID", id, "error", err)
		utils.RespondError(w, http.StatusInternalServerError, "Failed to update menu item")
		return
	}

	slog.Info("Menu item updated", "itemID", id)
	utils.RespondJSON(w, http.StatusOK, item)
}

// DeleteMenuItem - DELETE /menu/{id}
func (h *MenuHandler) DeleteMenuItem(w http.ResponseWriter, r *http.Request) {
	idStr := utils.ExtractID(r.URL.Path, "/menu/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	if err := h.menuService.DeleteMenuItem(id); err != nil {
		slog.Error("Failed to delete menu item", "itemID", id, "error", err)
		utils.RespondError(w, http.StatusInternalServerError, "Failed to delete menu item")
		return
	}

	slog.Info("Menu item deleted", "itemID", id)
	w.WriteHeader(http.StatusNoContent)
}
