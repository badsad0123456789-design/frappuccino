package handler

import (
	"cofe/internal/models"
	"cofe/storage/service"
	"encoding/json"
	"net/http"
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
		respondError(w, http.StatusInternalServerError, "Failed to calculate total sales")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"total_sales": total,
		"currency":    "USD",
	})
}

// GetPopularItems - GET /reports/popular-items
func (h *ReportHandler) GetPopularItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.reportService.GetPopularItems()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to get popular items")
		return
	}

	respondJSON(w, http.StatusOK, items)
}

// GetNumberOfOrderedItems - GET /orders/numberOfOrderedItems
func (h *ReportHandler) GetNumberOfOrderedItems(w http.ResponseWriter, r *http.Request) {
	startDate := r.URL.Query().Get("startDate")
	endDate := r.URL.Query().Get("endDate")

	result, err := h.reportService.GetNumberOfOrderedItems(startDate, endDate)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to get ordered items")
		return
	}

	respondJSON(w, http.StatusOK, result)
}

// FullTextSearch - GET /reports/search
func (h *ReportHandler) FullTextSearch(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	filter := r.URL.Query().Get("filter")
	minPrice := parseFloat(r.URL.Query().Get("minPrice"))
	maxPrice := parseFloat(r.URL.Query().Get("maxPrice"))

	if query == "" {
		respondError(w, http.StatusBadRequest, "Query parameter 'q' is required")
		return
	}

	response, err := h.reportService.FullTextSearch(query, filter, minPrice, maxPrice)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, response)
}

// GetOrderedItemsByPeriod - GET /orderedItemsByPeriod
func (h *ReportHandler) GetOrderedItemsByPeriod(w http.ResponseWriter, r *http.Request) {
	period := r.URL.Query().Get("period")
	month := r.URL.Query().Get("month")
	yearStr := r.URL.Query().Get("year")

	year := 0
	if yearStr != "" {
		year = parseInt(yearStr)
	}

	if period == "" {
		respondError(w, http.StatusBadRequest, "Parameter 'period' is required")
		return
	}

	response, err := h.reportService.GetOrderedItemsByPeriod(period, month, year)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, response)
}

// BatchProcessOrders - POST /orders/batch-process
func (h *ReportHandler) BatchProcessOrders(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Orders []*models.Order `json:"orders"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	response, err := h.reportService.BatchProcessOrders(req.Orders)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, response)
}
