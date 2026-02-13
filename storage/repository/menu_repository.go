package repository

import (
	"database/sql"
	"fmt"

	"cofe/internal/models"

	"github.com/lib/pq"
)

type MenuRepository interface {
	Create(item *models.MenuItem) error
	GetAll() ([]*models.MenuItem, error)
	GetByID(id int) (*models.MenuItem, error)
	Update(item *models.MenuItem) error
	Delete(id int) error
}

type PostgresMenuRepository struct {
	db *sql.DB
}

func NewPostgresMenuRepository(db *sql.DB) *PostgresMenuRepository {
	return &PostgresMenuRepository{db: db}
}

// Create - создать новый пункт меню
func (r *PostgresMenuRepository) Create(item *models.MenuItem) error {
	query := `
		INSERT INTO menu_items (name, description, price, category, tags, is_available)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`

	err := r.db.QueryRow(
		query,
		item.Name,
		item.Description,
		item.Price,
		item.Category,
		pq.Array(item.Tags), // Конвертируем []string в PostgreSQL array
		item.IsAvailable,
	).Scan(&item.ID)
	if err != nil {
		return fmt.Errorf("failed to create menu item: %v", err)
	}

	return nil
}

// GetAll - получить все пункты меню
func (r *PostgresMenuRepository) GetAll() ([]*models.MenuItem, error) {
	query := `
		SELECT id, name, description, price, category, tags, is_available
		FROM menu_items
		ORDER BY id
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get menu items: %v", err)
	}
	defer rows.Close()

	var items []*models.MenuItem
	for rows.Next() {
		var item models.MenuItem
		var tags pq.StringArray // Для чтения PostgreSQL array

		err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.Description,
			&item.Price,
			&item.Category,
			&tags,
			&item.IsAvailable,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan menu item: %v", err)
		}

		item.Tags = []string(tags) // Конвертируем обратно в []string
		items = append(items, &item)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating menu items: %v", err)
	}

	return items, nil
}

// GetByID - получить пункт меню по ID
func (r *PostgresMenuRepository) GetByID(id int) (*models.MenuItem, error) {
	query := `
		SELECT id, name, description, price, category, tags, is_available
		FROM menu_items
		WHERE id = $1
	`

	var item models.MenuItem
	var tags pq.StringArray

	err := r.db.QueryRow(query, id).Scan(
		&item.ID,
		&item.Name,
		&item.Description,
		&item.Price,
		&item.Category,
		&tags,
		&item.IsAvailable,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get menu item: %v", err)
	}

	item.Tags = []string(tags)
	return &item, nil
}

// Update - обновить пункт меню
func (r *PostgresMenuRepository) Update(item *models.MenuItem) error {
	query := `
		UPDATE menu_items
		SET name = $1,
		    description = $2,
		    price = $3,
		    category = $4,
		    tags = $5,
		    is_available = $6
		WHERE id = $7
	`

	result, err := r.db.Exec(
		query,
		item.Name,
		item.Description,
		item.Price,
		item.Category,
		pq.Array(item.Tags),
		item.IsAvailable,
		item.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update menu item: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("menu item not found")
	}

	return nil
}

// Delete - удалить пункт меню
func (r *PostgresMenuRepository) Delete(id int) error {
	query := `DELETE FROM menu_items WHERE id = $1`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete menu item: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("menu item not found")
	}

	return nil
}
