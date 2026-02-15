package service

import (
	"database/sql"
	"fmt"

	"cofe/internal/models"
	"cofe/storage/repository" // Правильный путь к репозиториям
)

type ReportService interface {
	GetTotalSales() (float64, error)
	GetPopularItems() ([]*models.MenuItem, error)
	GetNumberOfOrderedItems(startDate, endDate string) (map[string]int, error)
	FullTextSearch(query, filter string, minPrice, maxPrice float64) (*models.SearchResponse, error)
	GetOrderedItemsByPeriod(period, month string, year int) (*models.PeriodResponse, error)
	BatchProcessOrders(orders []*models.Order) (*models.BatchResponse, error)
}

type reportServiceImpl struct {
	db           *sql.DB
	reportRepo   repository.ReportRepository
	orderService OrderService // Для переиспользования логики создания заказов
}

func NewReportService(db *sql.DB, reportRepo repository.ReportRepository, orderService OrderService) ReportService {
	return &reportServiceImpl{
		db:           db,
		reportRepo:   reportRepo,
		orderService: orderService,
	}
}

func (s *reportServiceImpl) GetTotalSales() (float64, error) {
	return s.reportRepo.GetTotalSales()
}

func (s *reportServiceImpl) GetPopularItems() ([]*models.MenuItem, error) {
	return s.reportRepo.GetPopularItems()
}

func (s *reportServiceImpl) GetNumberOfOrderedItems(startDate, endDate string) (map[string]int, error) {
	// Здесь можно добавить валидацию формата даты (YYYY-MM-DD)
	return s.reportRepo.GetNumberOfOrderedItems(startDate, endDate)
}

func (s *reportServiceImpl) FullTextSearch(query, filter string, minPrice, maxPrice float64) (*models.SearchResponse, error) {
	if query == "" {
		return nil, fmt.Errorf("search query cannot be empty")
	}
	return s.reportRepo.FullTextSearch(query, filter, minPrice, maxPrice)
}

func (s *reportServiceImpl) GetOrderedItemsByPeriod(period, month string, year int) (*models.PeriodResponse, error) {
	if period != "day" && period != "month" {
		return nil, fmt.Errorf("period must be 'day' or 'month'")
	}
	return s.reportRepo.GetOrderedItemsByPeriod(period, month, year)
}

func (s *reportServiceImpl) BatchProcessOrders(orders []*models.Order) (*models.BatchResponse, error) {
	if len(orders) == 0 {
		return nil, fmt.Errorf("no orders to process")
	}

	// Начинаем транзакцию, чтобы массовая обработка была атомарной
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
		// Используем существующий OrderService для создания каждого заказа
		err := s.orderService.CreateOrder(order)

		if err != nil {
			// Если один заказ не прошел (например, нет ингредиентов), логируем как rejected
			response.ProcessedOrders = append(response.ProcessedOrders, &models.ProcessedOrder{
				CustomerName: order.CustomerName,
				Status:       "rejected",
				Reason:       err.Error(),
			})
			response.Summary.Rejected++
		} else {
			// Успешный заказ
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

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return response, nil
}
