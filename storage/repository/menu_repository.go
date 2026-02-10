package repository

import (
	"cofe/internal/models"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type MenuRepository interface {
	Create(item *models.MenuItem) error
	GetAll() ([]*models.MenuItem, error)
	GetByID(id string) (*models.MenuItem, error)
	Update(item *models.MenuItem) error
	Delete(id string) error
}

type JSONMenuRepository struct {
	filePath string
	mu       sync.RWMutex
}

func NewJSONMenuRepository(dataDir string) *JSONMenuRepository {
	return &JSONMenuRepository{
		filePath: filepath.Join(dataDir, "menu_items.json"),
	}
}

func (r *JSONMenuRepository) load() ([]*models.MenuItem, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	data, err := os.ReadFile(r.filePath)
	if os.IsNotExist(err) {
		return []*models.MenuItem{}, nil
	}
	if err != nil {
		return nil, err
	}

	var items []*models.MenuItem
	if len(data) == 0 {
		return []*models.MenuItem{}, nil
	}
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *JSONMenuRepository) save(items []*models.MenuItem) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(r.filePath, data, 0644)
}

func (r *JSONMenuRepository) CreateMenuItem() // INSERT

func (r *JSONMenuRepository) GetAllMenuItems() // SELECT

func (r *JSONMenuRepository) GetAllMenuItems9() // select where zhazu kerek

func (r *JSONMenuRepository) Update(item *models.MenuItem) error { // kerek biraq vrode ozgered
	items, err := r.load()
	if err != nil {
		return err
	}
	for i, m := range items {
		if m.ID == item.ID {
			items[i] = item
			return r.save(items)
		}
	}
	return fmt.Errorf("menu item not found")
}

func (r *JSONMenuRepository) Delete(id string) error { // tozhe vrode kerek
	items, err := r.load()
	if err != nil {
		return err
	}
	for i, item := range items {
		if item.ID == id {
			items = append(items[:i], items[i+1:]...)
			return r.save(items)
		}
	}
	return fmt.Errorf("menu item not found")
}
