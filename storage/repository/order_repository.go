package repository

import (
	"cofe/internal/models"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/lib/pq"
)

type OrderRepository interface {
	Create(order *models.Order) error
	GetAll() ([]*models.Order, error)
	GetByID(id int) (*models.Order, error)
	Update(order *models.Order) error
	UpdateStatus(id int, status string) error
	Delete(id int) error
}

type PostgresOrderRepository struct {
	db *sql.DB
}

func NewPostgresOrderRepository(db *sql.DB) *PostgresOrderRepository {
	return &PostgresOrderRepository{db: db}
}

// Create - создать заказ (с транзакцией!)
func (r *PostgresOrderRepository) Create(order *models.Order) error {
	// Начать транзакцию
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	// 1. Создать order
	orderQuery := `
		INSERT INTO orders (customer_name, status, total_amount, created_at, updated_at)
		VALUES ($1, $2, $3, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`

	err = tx.QueryRow(
		orderQuery,
		order.CustomerName,
		order.Status,
		order.TotalAmount,
	).Scan(&order.ID, &order.CreatedAt, &order.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create order: %v", err)
	}

	// 2. Создать order_items
	itemQuery := `
		INSERT INTO order_items (order_id, menu_item_id, quantity, price_at_order, customization)
		VALUES ($1, $2, $3, $4, $5)
	`

	for _, item := range order.Items {
		// Конвертировать customization в JSONB
		var customizationJSON []byte
		if item.Customization != nil {
			customizationJSON = item.Customization
		} else {
			customizationJSON = []byte("{}")
		}

		_, err = tx.Exec(
			itemQuery,
			order.ID,
			item.MenuItemID,
			item.Quantity,
			item.PriceAtOrder,
			customizationJSON,
		)

		if err != nil {
			return fmt.Errorf("failed to create order item: %v", err)
		}
	}

	// 3. Commit транзакции
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %v", err)
	}

	return nil
}

// GetAll - получить все заказы (с items!)
func (r *PostgresOrderRepository) GetAll() ([]*models.Order, error) {
	// 1. Получить все orders
	orderQuery := `
		SELECT id, customer_name, status, total_amount, created_at, updated_at
		FROM orders
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(orderQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to get orders: %v", err)
	}
	defer rows.Close()

	ordersMap := make(map[int]*models.Order)
	var orderIDs []int

	for rows.Next() {
		var order models.Order
		err := rows.Scan(
			&order.ID,
			&order.CustomerName,
			&order.Status,
			&order.TotalAmount,
			&order.CreatedAt,
			&order.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order: %v", err)
		}

		order.Items = []models.OrderItem{} // Инициализируем пустой массив
		ordersMap[order.ID] = &order
		orderIDs = append(orderIDs, order.ID)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating orders: %v", err)
	}

	// 2. Получить все order_items для этих заказов
	if len(orderIDs) > 0 {
		itemQuery := `
			SELECT order_id, menu_item_id, quantity, price_at_order, customization
			FROM order_items
			WHERE order_id = ANY($1)
			ORDER BY id
		`

		itemRows, err := r.db.Query(itemQuery, pq.Array(orderIDs))
		if err != nil {
			return nil, fmt.Errorf("failed to get order items: %v", err)
		}
		defer itemRows.Close()

		for itemRows.Next() {
			var orderID int
			var item models.OrderItem
			var customizationJSON []byte

			err := itemRows.Scan(
				&orderID,
				&item.MenuItemID,
				&item.Quantity,
				&item.PriceAtOrder,
				&customizationJSON,
			)
			if err != nil {
				return nil, fmt.Errorf("failed to scan order item: %v", err)
			}

			item.Customization = json.RawMessage(customizationJSON)

			// Добавить item к соответствующему order
			if order, exists := ordersMap[orderID]; exists {
				order.Items = append(order.Items, item)
			}
		}

		if err = itemRows.Err(); err != nil {
			return nil, fmt.Errorf("error iterating order items: %v", err)
		}
	}

	// 3. Конвертировать map в slice
	var orders []*models.Order
	for _, id := range orderIDs {
		orders = append(orders, ordersMap[id])
	}

	return orders, nil
}

// GetByID - получить заказ по ID (с items!)
func (r *PostgresOrderRepository) GetByID(id int) (*models.Order, error) {
	// 1. Получить order
	orderQuery := `
		SELECT id, customer_name, status, total_amount, created_at, updated_at
		FROM orders
		WHERE id = $1
	`

	var order models.Order
	err := r.db.QueryRow(orderQuery, id).Scan(
		&order.ID,
		&order.CustomerName,
		&order.Status,
		&order.TotalAmount,
		&order.CreatedAt,
		&order.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get order: %v", err)
	}

	// 2. Получить order_items
	itemQuery := `
		SELECT menu_item_id, quantity, price_at_order, customization
		FROM order_items
		WHERE order_id = $1
		ORDER BY id
	`

	rows, err := r.db.Query(itemQuery, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get order items: %v", err)
	}
	defer rows.Close()

	order.Items = []models.OrderItem{}
	for rows.Next() {
		var item models.OrderItem
		var customizationJSON []byte

		err := rows.Scan(
			&item.MenuItemID,
			&item.Quantity,
			&item.PriceAtOrder,
			&customizationJSON,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order item: %v", err)
		}

		item.Customization = json.RawMessage(customizationJSON)
		order.Items = append(order.Items, item)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating order items: %v", err)
	}

	return &order, nil
}

// Update - обновить заказ
func (r *PostgresOrderRepository) Update(order *models.Order) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	// 1. Обновить order
	orderQuery := `
		UPDATE orders
		SET customer_name = $1,
		    total_amount = $2,
		    updated_at = NOW()
		WHERE id = $3
	`

	result, err := tx.Exec(orderQuery, order.CustomerName, order.TotalAmount, order.ID)
	if err != nil {
		return fmt.Errorf("failed to update order: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %v", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("order not found")
	}

	// 2. Удалить старые order_items
	_, err = tx.Exec("DELETE FROM order_items WHERE order_id = $1", order.ID)
	if err != nil {
		return fmt.Errorf("failed to delete old order items: %v", err)
	}

	// 3. Создать новые order_items
	itemQuery := `
		INSERT INTO order_items (order_id, menu_item_id, quantity, price_at_order, customization)
		VALUES ($1, $2, $3, $4, $5)
	`

	for _, item := range order.Items {
		var customizationJSON []byte
		if item.Customization != nil {
			customizationJSON = item.Customization
		} else {
			customizationJSON = []byte("{}")
		}

		_, err = tx.Exec(
			itemQuery,
			order.ID,
			item.MenuItemID,
			item.Quantity,
			item.PriceAtOrder,
			customizationJSON,
		)
		if err != nil {
			return fmt.Errorf("failed to create order item: %v", err)
		}
	}

	// 4. Commit
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %v", err)
	}

	return nil
}

// UpdateStatus - обновить только статус (для CloseOrder!)
func (r *PostgresOrderRepository) UpdateStatus(id int, status string) error {
	query := `
		UPDATE orders
		SET status = $1, updated_at = NOW()
		WHERE id = $2
	`

	result, err := r.db.Exec(query, status, id)
	if err != nil {
		return fmt.Errorf("failed to update order status: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("order not found")
	}

	return nil
}

// Delete - удалить заказ
func (r *PostgresOrderRepository) Delete(id int) error {
	// ON DELETE CASCADE автоматически удалит order_items
	query := `DELETE FROM orders WHERE id = $1`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete order: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("order not found")
	}

	return nil
}
