package repository

import (
	"cofe/internal/models"
	"database/sql"
	"fmt"
)

type InventoryRepository interface {
	Create(item *models.Inventory) error
	GetAll() ([]*models.Inventory, error)
	GetByID(id int) (*models.Inventory, error)
	Update(item *models.Inventory) error
	Delete(id int) error
	GetLeftovers(sortBy string, page, pageSize int) (*models.LeftoversResponse, error)
}

type PostgresInventoryRepository struct {
	db *sql.DB
}

func NewPostgresInventoryRepository(db *sql.DB) *PostgresInventoryRepository {
	return &PostgresInventoryRepository{db: db}
}

// Create - создать новый инвентарь
func (r *PostgresInventoryRepository) Create(item *models.Inventory) error {
	query := `
		INSERT INTO inventory (name, quantity, unit, last_updated)
		VALUES ($1, $2, $3, NOW())
		RETURNING id
	`

	err := r.db.QueryRow(
		query,
		item.Name,
		item.Quantity,
		item.Unit,
	).Scan(&item.ID)
	if err != nil {
		return fmt.Errorf("failed to create inventory item: %v", err)
	}

	return nil
}

// GetAll - получить весь инвентарь
func (r *PostgresInventoryRepository) GetAll() ([]*models.Inventory, error) {
	query := `
		SELECT id, name, quantity, unit, last_updated
		FROM inventory
		ORDER BY id
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get inventory: %v", err)
	}
	defer rows.Close()

	var items []*models.Inventory
	for rows.Next() {
		var item models.Inventory
		err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.Quantity,
			&item.Unit,
			&item.LastUpdated,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan inventory: %v", err)
		}
		items = append(items, &item)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating inventory: %v", err)
	}

	return items, nil
}

// GetByID - получить инвентарь по ID
func (r *PostgresInventoryRepository) GetByID(id int) (*models.Inventory, error) {
	query := `
		SELECT id, name, quantity, unit, last_updated
		FROM inventory
		WHERE id = $1
	`

	var item models.Inventory
	err := r.db.QueryRow(query, id).Scan(
		&item.ID,
		&item.Name,
		&item.Quantity,
		&item.Unit,
		&item.LastUpdated,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get inventory by id: %v", err)
	}

	return &item, nil
}

// Update - обновить инвентарь
func (r *PostgresInventoryRepository) Update(item *models.Inventory) error {
	query := `
		UPDATE inventory
		SET name = $1,
		    quantity = $2,
		    unit = $3,
		    last_updated = NOW()
		WHERE id = $4
	`

	result, err := r.db.Exec(
		query,
		item.Name,
		item.Quantity,
		item.Unit,
		item.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update inventory: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("inventory item not found")
	}

	return nil
}

// Delete - удалить инвентарь
func (r *PostgresInventoryRepository) Delete(id int) error {
	query := `DELETE FROM inventory WHERE id = $1`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete inventory: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("inventory item not found")
	}

	return nil
}

// GetLeftovers - получить остатки с пагинацией и сортировкой
func (r *PostgresInventoryRepository) GetLeftovers(sortBy string, page, pageSize int) (*models.LeftoversResponse, error) {
	// Подсчитать общее количество
	var totalCount int
	countQuery := `SELECT COUNT(*) FROM inventory`
	err := r.db.QueryRow(countQuery).Scan(&totalCount)
	if err != nil {
		return nil, fmt.Errorf("failed to count inventory: %v", err)
	}

	// Вычислить пагинацию
	totalPages := (totalCount + pageSize - 1) / pageSize
	offset := (page - 1) * pageSize
	hasNextPage := page < totalPages

	// Построить ORDER BY
	orderBy := "quantity DESC" // default
	if sortBy == "price" {
		orderBy = "price_per_unit DESC"
	} else if sortBy == "quantity" {
		orderBy = "quantity DESC"
	}

	// Получить данные
	query := fmt.Sprintf(`
		SELECT id, name, quantity, unit
		FROM inventory
		ORDER BY %s
		LIMIT $1 OFFSET $2
	`, orderBy)

	rows, err := r.db.Query(query, pageSize, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get leftovers: %v", err)
	}
	defer rows.Close()

	var items []models.InventoryItem
	for rows.Next() {
		var item models.InventoryItem
		err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.Quantity,
			&item.Unit,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan leftover: %v", err)
		}
		items = append(items, item)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating leftovers: %v", err)
	}

	response := &models.LeftoversResponse{
		CurrentPage: page,
		HasNextPage: hasNextPage,
		PageSize:    pageSize,
		TotalPages:  totalPages,
		Data:        items,
	}

	return response, nil
}
