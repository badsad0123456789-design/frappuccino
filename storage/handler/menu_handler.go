package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"cofe/internal/models"
	"cofe/storage/service" // Исправлен путь к сервисам
	"cofe/storage/utils"   // Используем твой пакет утилит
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
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusCreated, item)
}

// GetMenuItems - GET /menu
func (h *MenuHandler) GetMenuItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.menuService.GetAllMenuItems()
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to retrieve menu items")
		return
	}
	utils.RespondJSON(w, http.StatusOK, items)
}

// GetMenuItem - GET /menu/{id}
func (h *MenuHandler) GetMenuItem(w http.ResponseWriter, r *http.Request) {
	idStr := utils.ExtractID(r.URL.Path, "/menu/")
	id, err := strconv.Atoi(idStr) // Конвертируем string -> int для Postgres
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	item, err := h.menuService.GetMenuItemByID(id)
	if err != nil {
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

	// Передаем ID в сервис для обновления конкретной позиции
	if err := h.menuService.UpdateMenuItem(id, &item); err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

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
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// HandleMenu - router для /menu
func (h *MenuHandler) HandleMenu(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.GetMenuItems(w, r)
	case http.MethodPost:
		h.CreateMenuItem(w, r)
	default:
		utils.RespondError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// HandleMenuByID - router для /menu/{id}
func (h *MenuHandler) HandleMenuByID(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.GetMenuItem(w, r)
	case http.MethodPut:
		h.UpdateMenuItem(w, r)
	case http.MethodDelete:
		h.DeleteMenuItem(w, r)
	default:
		utils.RespondError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}
