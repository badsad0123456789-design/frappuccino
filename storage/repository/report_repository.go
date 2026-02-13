package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"cofe/internal/models"
)

type ReportRepository interface {
	GetNumberOfOrderedItems(startDate, endDate string) (map[string]int, error)
	FullTextSearch(query, filter string, minPrice, maxPrice float64) (*models.SearchResponse, error)
	GetOrderedItemsByPeriod(period, month string, year int) (*models.PeriodResponse, error)
	GetRecentInventoryUpdates(limit int) ([]models.InventoryUpdate, error)
	GetTotalSales() (float64, error)
	GetPopularItems() ([]*models.MenuItem, error)
}

type PostgresReportRepository struct {
	db *sql.DB
}

func NewPostgresReportRepository(db *sql.DB) *PostgresReportRepository {
	return &PostgresReportRepository{db: db}
}

// GetNumberOfOrderedItems - количество заказанных товаров за период
func (r *PostgresReportRepository) GetNumberOfOrderedItems(startDate, endDate string) (map[string]int, error) {
	query := `
		SELECT 
			mi.name,
			COALESCE(SUM(oi.quantity), 0)::int as total
		FROM menu_items mi
		LEFT JOIN order_items oi ON mi.id = oi.menu_item_id
		LEFT JOIN orders o ON oi.order_id = o.id
		WHERE ($1 = '' OR o.created_at >= $1::timestamptz)
		  AND ($2 = '' OR o.created_at <= $2::timestamptz)
		GROUP BY mi.name
		ORDER BY mi.name
	`

	rows, err := r.db.Query(query, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get ordered items: %v", err)
	}
	defer rows.Close()

	result := make(map[string]int)
	for rows.Next() {
		var name string
		var total int

		err := rows.Scan(&name, &total)
		if err != nil {
			return nil, fmt.Errorf("failed to scan: %v", err)
		}

		result[name] = total
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating: %v", err)
	}

	return result, nil
}

// FullTextSearch - полнотекстовый поиск
func (r *PostgresReportRepository) FullTextSearch(query, filter string, minPrice, maxPrice float64) (*models.SearchResponse, error) {
	response := &models.SearchResponse{
		MenuItems: []models.SearchMenuItem{},
		Orders:    []models.SearchOrder{},
	}

	// Поиск в меню
	if filter == "" || filter == "all" || strings.Contains(filter, "menu") {
		menuQuery := `
			SELECT 
				id, name, description, price,
				ts_rank(to_tsvector('english', name || ' ' || description), 
						plainto_tsquery('english', $1)) as relevance
			FROM menu_items
			WHERE to_tsvector('english', name || ' ' || description) 
				  @@ plainto_tsquery('english', $1)
			  AND ($2 = 0 OR price >= $2)
			  AND ($3 = 0 OR price <= $3)
			ORDER BY relevance DESC
			LIMIT 10
		`

		rows, err := r.db.Query(menuQuery, query, minPrice, maxPrice)
		if err != nil {
			return nil, fmt.Errorf("failed to search menu: %v", err)
		}
		defer rows.Close()

		for rows.Next() {
			var item models.SearchMenuItem
			err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.Relevance)
			if err != nil {
				return nil, fmt.Errorf("failed to scan menu item: %v", err)
			}
			response.MenuItems = append(response.MenuItems, item)
		}
	}

	// Поиск в заказах
	if filter == "" || filter == "all" || strings.Contains(filter, "orders") {
		orderQuery := `
			SELECT DISTINCT
				o.id,
				o.customer_name,
				o.total_amount,
				ts_rank(to_tsvector('english', o.customer_name), 
						plainto_tsquery('english', $1)) as relevance
			FROM orders o
			WHERE to_tsvector('english', o.customer_name) 
				  @@ plainto_tsquery('english', $1)
			  AND ($2 = 0 OR o.total_amount >= $2)
			  AND ($3 = 0 OR o.total_amount <= $3)
			ORDER BY relevance DESC
			LIMIT 10
		`

		rows, err := r.db.Query(orderQuery, query, minPrice, maxPrice)
		if err != nil {
			return nil, fmt.Errorf("failed to search orders: %v", err)
		}
		defer rows.Close()

		for rows.Next() {
			var orderSearchResult models.SearchOrder
			err := rows.Scan(&orderSearchResult.ID, &orderSearchResult.CustomerName, &orderSearchResult.Total, &orderSearchResult.Relevance)
			if err != nil {
				return nil, fmt.Errorf("failed to scan order: %v", err)
			}

			// Получить items для этого заказа
			itemsQuery := `
				SELECT mi.name
				FROM order_items oi
				JOIN menu_items mi ON oi.menu_item_id = mi.id
				WHERE oi.order_id = $1
			`
			itemRows, err := r.db.Query(itemsQuery, orderSearchResult.ID)
			if err != nil {
				continue
			}

			orderSearchResult.Items = []string{}
			for itemRows.Next() {
				var itemName string
				itemRows.Scan(&itemName)
				orderSearchResult.Items = append(orderSearchResult.Items, itemName)
			}
			itemRows.Close()

			response.Orders = append(response.Orders, orderSearchResult)
		}
	}

	response.TotalMatches = len(response.MenuItems) + len(response.Orders)
	return response, nil
}

// GetOrderedItemsByPeriod - товары по периодам
func (r *PostgresReportRepository) GetOrderedItemsByPeriod(period, month string, year int) (*models.PeriodResponse, error) {
	response := &models.PeriodResponse{
		Period:       period,
		OrderedItems: []map[string]int{},
	}

	if period == "day" {
		// По дням месяца
		response.Month = month

		query := `
			SELECT 
				EXTRACT(DAY FROM o.created_at)::int as day,
				COUNT(oi.id)::int as total
			FROM orders o
			JOIN order_items oi ON o.id = oi.order_id
			WHERE EXTRACT(MONTH FROM o.created_at) = $1
			  AND EXTRACT(YEAR FROM o.created_at) = $2
			GROUP BY day
			ORDER BY day
		`

		monthNum := monthToNumber(month)
		rows, err := r.db.Query(query, monthNum, year)
		if err != nil {
			return nil, fmt.Errorf("failed to get items by day: %v", err)
		}
		defer rows.Close()

		for rows.Next() {
			var day, total int
			rows.Scan(&day, &total)

			dayStr := fmt.Sprintf("%d", day)
			response.OrderedItems = append(response.OrderedItems, map[string]int{dayStr: total})
		}

	} else if period == "month" {
		// По месяцам года
		response.Year = fmt.Sprintf("%d", year)

		query := `
			SELECT 
				EXTRACT(MONTH FROM o.created_at)::int as month,
				COUNT(oi.id)::int as total
			FROM orders o
			JOIN order_items oi ON o.id = oi.order_id
			WHERE EXTRACT(YEAR FROM o.created_at) = $1
			GROUP BY month
			ORDER BY month
		`

		rows, err := r.db.Query(query, year)
		if err != nil {
			return nil, fmt.Errorf("failed to get items by month: %v", err)
		}
		defer rows.Close()

		for rows.Next() {
			var monthNum, total int
			rows.Scan(&monthNum, &total)

			monthName := numberToMonth(monthNum)
			response.OrderedItems = append(response.OrderedItems, map[string]int{monthName: total})
		}
	}

	return response, nil
}

// GetRecentInventoryUpdates - последние обновления инвентаря
func (r *PostgresReportRepository) GetRecentInventoryUpdates(limit int) ([]models.InventoryUpdate, error) {
	query := `
		SELECT 
			it.inventory_id,
			i.name,
			ABS(it.quantity) as quantity_used,
			i.quantity as remaining
		FROM inventory_transactions it
		JOIN inventory i ON it.inventory_id = i.id
		WHERE it.quantity < 0
		ORDER BY it.created_at DESC
		LIMIT $1
	`

	rows, err := r.db.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get inventory updates: %v", err)
	}
	defer rows.Close()

	var updates []models.InventoryUpdate
	for rows.Next() {
		var update models.InventoryUpdate
		err := rows.Scan(&update.IngredientID, &update.Name, &update.QuantityUsed, &update.Remaining)
		if err != nil {
			return nil, fmt.Errorf("failed to scan inventory update: %v", err)
		}
		updates = append(updates, update)
	}

	return updates, nil
}

// GetTotalSales - общая сумма продаж
func (r *PostgresReportRepository) GetTotalSales() (float64, error) {
	query := `
		SELECT COALESCE(SUM(total_amount), 0)
		FROM orders
		WHERE status = 'closed'
	`

	var total float64
	err := r.db.QueryRow(query).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("failed to get total sales: %v", err)
	}

	return total, nil
}

// GetPopularItems - популярные товары
func (r *PostgresReportRepository) GetPopularItems() ([]*models.MenuItem, error) {
	query := `
		SELECT 
			mi.id, mi.name, mi.description, mi.price, mi.category,
			COUNT(oi.id) as order_count
		FROM menu_items mi
		LEFT JOIN order_items oi ON mi.id = oi.menu_item_id
		GROUP BY mi.id
		ORDER BY order_count DESC
		LIMIT 10
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get popular items: %v", err)
	}
	defer rows.Close()

	var items []*models.MenuItem
	for rows.Next() {
		var item models.MenuItem
		var orderCount int

		err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.Category, &orderCount)
		if err != nil {
			return nil, fmt.Errorf("failed to scan: %v", err)
		}

		items = append(items, &item)
	}

	return items, nil
}

// Helper functions
func monthToNumber(month string) int {
	months := map[string]int{
		"january": 1, "february": 2, "march": 3, "april": 4,
		"may": 5, "june": 6, "july": 7, "august": 8,
		"september": 9, "october": 10, "november": 11, "december": 12,
	}
	return months[strings.ToLower(month)]
}

func numberToMonth(num int) string {
	months := []string{
		"", "january", "february", "march", "april", "may", "june",
		"july", "august", "september", "october", "november", "december",
	}
	if num >= 1 && num <= 12 {
		return months[num]
	}
	return ""
}
