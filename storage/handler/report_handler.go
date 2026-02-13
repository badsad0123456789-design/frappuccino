package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"cofe/internal/models"
	"cofe/storage/service"
	"cofe/storage/utils"
)

type ReportHandler struct {
	reportService service.ReportService
}

func NewReportHandler(reportService service.ReportService) *ReportHandler {
	return &ReportHandler{reportService: reportService}
}

// GetTotalSales - GET /reports/total-sales
func (h *ReportHandler) GetTotalSales(w http.ResponseWriter, r *http.Request) {
	total, err := h.reportService.GetTotalSales()
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to calculate total sales")
		return
	}

	utils.RespondJSON(w, http.StatusOK, map[string]interface{}{
		"total_sales": total,
		"currency":    "USD",
	})
}

// GetPopularItems - GET /reports/popular-items
func (h *ReportHandler) GetPopularItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.reportService.GetPopularItems()
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to get popular items")
		return
	}

	utils.RespondJSON(w, http.StatusOK, items)
}

// GetNumberOfOrderedItems - GET /reports/ordered-count
func (h *ReportHandler) GetNumberOfOrderedItems(w http.ResponseWriter, r *http.Request) {
	startDate := r.URL.Query().Get("startDate")
	endDate := r.URL.Query().Get("endDate")

	result, err := h.reportService.GetNumberOfOrderedItems(startDate, endDate)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Failed to get ordered items count")
		return
	}

	utils.RespondJSON(w, http.StatusOK, result)
}

// FullTextSearch - GET /reports/search
func (h *ReportHandler) FullTextSearch(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	filter := r.URL.Query().Get("filter")

	// Парсим цены из строки в float64
	minPrice, _ := strconv.ParseFloat(r.URL.Query().Get("minPrice"), 64)
	maxPrice, _ := strconv.ParseFloat(r.URL.Query().Get("maxPrice"), 64)

	if query == "" {
		utils.RespondError(w, http.StatusBadRequest, "Query parameter 'q' is required")
		return
	}

	response, err := h.reportService.FullTextSearch(query, filter, minPrice, maxPrice)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusOK, response)
}

// GetOrderedItemsByPeriod - GET /reports/period
func (h *ReportHandler) GetOrderedItemsByPeriod(w http.ResponseWriter, r *http.Request) {
	period := r.URL.Query().Get("period")
	month := r.URL.Query().Get("month")
	yearStr := r.URL.Query().Get("year")

	year, _ := strconv.Atoi(yearStr)

	if period == "" {
		utils.RespondError(w, http.StatusBadRequest, "Parameter 'period' is required")
		return
	}

	response, err := h.reportService.GetOrderedItemsByPeriod(period, month, year)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusOK, response)
}

// BatchProcessOrders - POST /orders/batch-process
func (h *ReportHandler) BatchProcessOrders(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Orders []*models.Order `json:"orders"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	response, err := h.reportService.BatchProcessOrders(req.Orders)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusOK, response)
}
