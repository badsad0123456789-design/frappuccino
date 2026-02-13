package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"cofe/internal/models"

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

// Create - create order (with transaction!)
func (r *PostgresOrderRepository) Create(order *models.Order) error {
	// Begin transaction
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	// 1. Create order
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

	// 2. Create order_items
	itemQuery := `
		INSERT INTO order_items (order_id, menu_item_id, quantity, price_at_order, customization)
		VALUES ($1, $2, $3, $4, $5)
	`

	for _, item := range order.Items {
		// Convert customization to JSONB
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

	// 3. Commit transaction
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %v", err)
	}

	return nil
}

// GetAll - get all orders (with items!)
func (r *PostgresOrderRepository) GetAll() ([]*models.Order, error) {
	// 1. Get all orders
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

		order.Items = []models.OrderItem{} // Initialize empty array
		ordersMap[order.ID] = &order
		orderIDs = append(orderIDs, order.ID)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating orders: %v", err)
	}

	// 2. Get all order_items for these orders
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

			// Add item to corresponding order
			if order, exists := ordersMap[orderID]; exists {
				order.Items = append(order.Items, item)
			}
		}

		if err = itemRows.Err(); err != nil {
			return nil, fmt.Errorf("error iterating order items: %v", err)
		}
	}

	// 3. Convert map to slice
	var orders []*models.Order
	for _, id := range orderIDs {
		orders = append(orders, ordersMap[id])
	}

	return orders, nil
}

// GetByID - get order by ID (with items!)
func (r *PostgresOrderRepository) GetByID(id int) (*models.Order, error) {
	// 1. Get order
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

	// 2. Get order_items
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

// Update - update order
// Update - update order
func (r *PostgresOrderRepository) Update(order *models.Order) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	// 1. Update order (Добавлен статус $2 и сдвинуты индексы остальных полей)
	orderQuery := `
        UPDATE orders
        SET customer_name = $1,
            status = $2,
total_amount = CASE WHEN $3 = 0 THEN total_amount ELSE $3 END, -- Если пришел 0, оставляем старую сумму
            updated_at = NOW()
        WHERE id = $4
    `

	// Мы передаем order.Status, чтобы изменения из PUT сохранялись
	result, err := tx.Exec(orderQuery, order.CustomerName, order.Status, order.TotalAmount, order.ID)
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

	// 2. Обновляем товары ТОЛЬКО если они были переданы в запросе.
	// Если слайс пустой, мы считаем, что пользователь просто обновляет метаданные заказа (имя/статус)
	if len(order.Items) > 0 {
		// Удаляем старые только при наличии новых
		_, err = tx.Exec("DELETE FROM order_items WHERE order_id = $1", order.ID)
		if err != nil {
			return fmt.Errorf("failed to delete old order items: %v", err)
		}

		// Вставляем новые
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
	}

	// 3. Commit
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %v", err)
	}

	return nil
}

// UpdateStatus - update only status (for CloseOrder!)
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

// Delete - delete order
func (r *PostgresOrderRepository) Delete(id int) error {
	// ON DELETE CASCADE will automatically delete order_items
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
