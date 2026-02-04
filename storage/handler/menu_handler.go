package handler

import (
	"encoding/json"
	"hot-coffee/internal/service"
	"hot-coffee/models"
	"hot-coffee/utils"
	"log/slog"
	"net/http"
)

type MenuHandler struct {
	menuService service.MenuService
}

func NewMenuHandler(menuService service.MenuService) *MenuHandler {
	return &MenuHandler{menuService: menuService}
}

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

func (h *MenuHandler) GetMenuItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.menuService.GetAllMenuItems()
	if err != nil {
		slog.Error("Failed to get menu items", "error", err)
		utils.RespondError(w, http.StatusInternalServerError, "Failed to retrieve menu items")
		return
	}
	utils.RespondJSON(w, http.StatusOK, items)
}

func (h *MenuHandler) GetMenuItem(w http.ResponseWriter, r *http.Request) {
	id := utils.ExtractID(r.URL.Path, "/menu/")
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

func (h *MenuHandler) UpdateMenuItem(w http.ResponseWriter, r *http.Request) {
	id := utils.ExtractID(r.URL.Path, "/menu/")
	var item models.MenuItem
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	item.ID = id

	if err := h.menuService.UpdateMenuItem(&item); err != nil {
		slog.Error("Failed to update menu item", "itemID", id, "error", err)
		utils.RespondError(w, http.StatusInternalServerError, "Failed to update menu item")
		return
	}

	slog.Info("Menu item updated", "itemID", id)
	utils.RespondJSON(w, http.StatusOK, item)
}

func (h *MenuHandler) DeleteMenuItem(w http.ResponseWriter, r *http.Request) {
	id := utils.ExtractID(r.URL.Path, "/menu/")
	if err := h.menuService.DeleteMenuItem(id); err != nil {
		slog.Error("Failed to delete menu item", "itemID", id, "error", err)
		utils.RespondError(w, http.StatusInternalServerError, "Failed to delete menu item")
		return
	}

	slog.Info("Menu item deleted", "itemID", id)
	w.WriteHeader(http.StatusNoContent)
}
