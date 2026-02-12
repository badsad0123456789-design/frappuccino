package handler

import (
	"hot-coffee/internal/service"
	"hot-coffee/utils"
	"log/slog"
	"net/http"
)

type ReportHandler struct {
	reportService service.ReportService
}

func NewReportHandler(reportService service.ReportService) *ReportHandler {
	return &ReportHandler{reportService: reportService}
}

func (h *ReportHandler) GetTotalSales(w http.ResponseWriter, r *http.Request) {
	total, err := h.reportService.GetTotalSales()
	if err != nil {
		slog.Error("Failed to calculate total sales", "error", err)
		utils.RespondError(w, http.StatusInternalServerError, "Failed to calculate total sales")
		return
	}

	utils.RespondJSON(w, http.StatusOK, map[string]interface{}{
		"total_sales": total,
		"currency":    "USD",
	})
}

func (h *ReportHandler) GetPopularItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.reportService.GetPopularItems()
	if err != nil {
		slog.Error("Failed to get popular items", "error", err)
		utils.RespondError(w, http.StatusInternalServerError, "Failed to get popular items")
		return
	}

	utils.RespondJSON(w, http.StatusOK, items)
}
