package service

import (
	"cofe/internal/models"
	"cofe/storage/repository"
	"database/sql"
	"fmt"
)

type ReportService interface {
	GetNumberOfOrderedItems(startDate, endDate string) (map[string]int, error)
	FullTextSearch(query, filter string, minPrice, maxPrice float64) (*models.SearchResponse, error)
	GetOrderedItemsByPeriod(period, month string, year int) (*models.PeriodResponse, error)
	BatchProcessOrders(orders []*models.Order) (*models.BatchResponse, error)
	GetTotalSales() (float64, error)
	GetPopularItems() ([]*models.MenuItem, error)
}

type ReportServiceImpl struct {
	db           *sql.DB
	reportRepo   repository.ReportRepository
	orderService OrderService // For reusing logic
}

func NewReportService(db *sql.DB, reportRepo repository.ReportRepository, orderService OrderService) *ReportServiceImpl {
	return &ReportServiceImpl{
		db:           db,
		reportRepo:   reportRepo,
		orderService: orderService,
	}
}

func (s *ReportServiceImpl) GetNumberOfOrderedItems(startDate, endDate string) (map[string]int, error) {
	// Date validation (optional)
	return s.reportRepo.GetNumberOfOrderedItems(startDate, endDate)
}

func (s *ReportServiceImpl) FullTextSearch(query, filter string, minPrice, maxPrice float64) (*models.SearchResponse, error) {
	if query == "" {
		return nil, fmt.Errorf("search query cannot be empty")
	}

	return s.reportRepo.FullTextSearch(query, filter, minPrice, maxPrice)
}

func (s *ReportServiceImpl) GetOrderedItemsByPeriod(period, month string, year int) (*models.PeriodResponse, error) {
	if period != "day" && period != "month" {
		return nil, fmt.Errorf("period must be 'day' or 'month'")
	}

	return s.reportRepo.GetOrderedItemsByPeriod(period, month, year)
}

func (s *ReportServiceImpl) BatchProcessOrders(orders []*models.Order) (*models.BatchResponse, error) {
	if len(orders) == 0 {
		return nil, fmt.Errorf("no orders to process")
	}

	// Begin transaction
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	response := &models.BatchResponse{
		ProcessedOrders: make([]*models.ProcessedOrder, 0),
		Summary:         &models.BatchSummary{},
	}

	for _, order := range orders {
		// Validation via service
		err := s.orderService.CreateOrder(order)

		if err != nil {
			// Order rejected
			response.ProcessedOrders = append(response.ProcessedOrders, &models.ProcessedOrder{
				CustomerName: order.CustomerName,
				Status:       "rejected",
				Reason:       err.Error(),
			})
			response.Summary.Rejected++
		} else {
			// Order accepted
			response.ProcessedOrders = append(response.ProcessedOrders, &models.ProcessedOrder{
				OrderID:      order.ID,
				CustomerName: order.CustomerName,
				Status:       "accepted",
				Total:        order.TotalAmount,
			})
			response.Summary.Accepted++
			response.Summary.TotalRevenue += order.TotalAmount
		}
	}

	response.Summary.TotalOrders = len(orders)

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return response, nil
}

func (s *ReportServiceImpl) GetTotalSales() (float64, error) {
	return s.reportRepo.GetTotalSales()
}

func (s *ReportServiceImpl) GetPopularItems() ([]*models.MenuItem, error) {
	return s.reportRepo.GetPopularItems()
}
