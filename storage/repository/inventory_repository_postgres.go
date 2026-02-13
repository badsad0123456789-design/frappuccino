package repository

import (
	"database/sql"
	"fmt"
	"math"

	"cofe/internal/models"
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

// Изменено возвращаемое значение на интерфейс для гибкости
func NewPostgresInventoryRepository(db *sql.DB) InventoryRepository {
	return &PostgresInventoryRepository{db: db}
}

// Create - create new inventory item
func (r *PostgresInventoryRepository) Create(item *models.Inventory) error {
	query := `
        INSERT INTO inventory (name, quantity, unit, last_updated)
        VALUES ($1, $2, $3, NOW())
        RETURNING id, last_updated
    `

	err := r.db.QueryRow(
		query,
		item.Name,
		item.Quantity,
		item.Unit,
	).Scan(&item.ID, &item.LastUpdated)
	if err != nil {
		return fmt.Errorf("failed to create inventory item: %v", err)
	}

	return nil
}

// GetAll - get all inventory items
func (r *PostgresInventoryRepository) GetAll() ([]*models.Inventory, error) {
	query := `
        SELECT id, name, quantity, unit, last_updated
        FROM inventory
        ORDER BY id
    `

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get inventory items: %v", err)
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
			return nil, fmt.Errorf("failed to scan inventory item: %v", err)
		}

		items = append(items, &item)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating inventory items: %v", err)
	}

	return items, nil
}

// GetByID - get inventory item by ID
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
		return nil, fmt.Errorf("failed to get inventory item: %v", err)
	}

	return &item, nil
}

// Update - update inventory item
func (r *PostgresInventoryRepository) Update(item *models.Inventory) error {
	query := `
        UPDATE inventory
        SET name = $1,
            quantity = $2,
            unit = $3,
            last_updated = NOW()
        WHERE id = $4
        RETURNING last_updated
    `

	err := r.db.QueryRow(
		query,
		item.Name,
		item.Quantity,
		item.Unit,
		item.ID,
	).Scan(&item.LastUpdated)

	if err == sql.ErrNoRows {
		return fmt.Errorf("inventory item not found")
	}
	if err != nil {
		return fmt.Errorf("failed to update inventory item: %v", err)
	}

	return nil
}

// Delete - delete inventory item
func (r *PostgresInventoryRepository) Delete(id int) error {
	query := `DELETE FROM inventory WHERE id = $1`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete inventory item: %v", err)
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

// GetLeftovers - get inventory with pagination and sorting
func (r *PostgresInventoryRepository) GetLeftovers(sortBy string, page, pageSize int) (*models.LeftoversResponse, error) {
	// Validate sortBy
	orderColumn := "quantity"
	if sortBy == "name" {
		orderColumn = "name"
	}

	// Count total items
	var totalItems int
	countQuery := `SELECT COUNT(*) FROM inventory`
	err := r.db.QueryRow(countQuery).Scan(&totalItems)
	if err != nil {
		return nil, fmt.Errorf("failed to count inventory: %v", err)
	}

	// Calculate pagination
	totalPages := int(math.Ceil(float64(totalItems) / float64(pageSize)))
	if totalPages == 0 {
		totalPages = 1
	} // Чтобы не было 0 страниц
	offset := (page - 1) * pageSize
	hasNextPage := page < totalPages

	// Get data
	query := fmt.Sprintf(`
        SELECT id, name, quantity, unit, last_updated
        FROM inventory
        ORDER BY %s
        LIMIT $1 OFFSET $2
    `, orderColumn)

	rows, err := r.db.Query(query, pageSize, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get inventory leftovers: %v", err)
	}
	defer rows.Close()

	// Используем models.Inventory, чтобы соответствовать Data []Inventory в LeftoversResponse
	var items []models.Inventory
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
			return nil, fmt.Errorf("failed to scan inventory item: %v", err)
		}
		items = append(items, item)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating inventory: %v", err)
	}

	response := &models.LeftoversResponse{
		CurrentPage: page,
		HasNextPage: hasNextPage,
		PageSize:    pageSize,
		TotalPages:  totalPages,
		Data:        items, // Теперь типы совпадают
	}

	return response, nil
}
