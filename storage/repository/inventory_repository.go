package repository

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type InventoryRepository interface {
	Create(item *models.InventoryItem) error
	GetAll() ([]*models.InventoryItem, error)
	GetByID(id string) (*models.InventoryItem, error)
	Update(item *models.InventoryItem) error
	Delete(id string) error
	DeductIngredients(ingredients map[string]float64) error
	GetByName(name string) (*models.InventoryItem, error)
}

type JSONInventoryRepository struct {
	filePath string
	mu       sync.RWMutex
}

func NewJSONInventoryRepository(dataDir string) *JSONInventoryRepository {
	return &JSONInventoryRepository{
		filePath: filepath.Join(dataDir, "inventory.json"),
	}
}

func (r *JSONInventoryRepository) load() ([]*models.InventoryItem, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	data, err := os.ReadFile(r.filePath)
	if os.IsNotExist(err) {
		return []*models.InventoryItem{}, nil
	}
	if err != nil {
		return nil, err
	}

	var items []*models.InventoryItem
	if len(data) == 0 {
		return []*models.InventoryItem{}, nil
	}
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *JSONInventoryRepository) save(items []*models.InventoryItem) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(r.filePath, data, 0644)
}

func (r *JSONInventoryRepository) CreateInventoryItem(item *models.InventoryItem) error { // vrode kak osylai
	items, err := r.load()
	if err != nil {
		return err
	}
	for _, it := range items {
		if it.IngredientID == item.IngredientID {
			return fmt.Errorf("item already exists")
		}
	}
	items = append(items, item)
	return r.save(items)
}

func (r *JSONInventoryRepository) GetAllInventory() ([]*models.InventoryItem, error) {
	return r.load()
}

func (r *JSONInventoryRepository) GetInventoryByID(id string) (*models.InventoryItem, error) {
	items, err := r.load()
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		if item.IngredientID == id {
			return item, nil
		}
	}
	return nil, nil
}

func (r *JSONInventoryRepository) UpdateInventory(itemForUpdate *models.InventoryItem) error {
	items, err := r.load()
	if err != nil {
		return err
	}
	for i, inv := range items {
		if inv.IngredientID == itemForUpdate.IngredientID {
			items[i] = itemForUpdate
			return r.save(items)
		}
	}
	return fmt.Errorf("inventory item not found")
}

func (r *JSONInventoryRepository) DeleteInventory(id string) error {
	items, err := r.load()
	if err != nil {
		return err
	}
	for i, item := range items {
		if item.IngredientID == id {
			items = append(items[:i], items[i+1:]...)
			return r.save(items)
		}
	}
	return fmt.Errorf("inventory item not found")
}

func (r *JSONInventoryRepository) DeductIngredients(ingredients map[string]float64) error {
	items, err := r.load()
	if err != nil {
		return err
	}

	for _, item := range items {
		if qty, ok := ingredients[item.IngredientID]; ok {
			item.Quantity -= qty
		}
	}

	return r.save(items)
}

func (r *JSONInventoryRepository) GetByName(name string) (*models.InventoryItem, error) {
	items, err := r.load()
	if err != nil {
		return nil, err
	}

	for _, item := range items {
		if item.Name == name {
			return item, nil
		}
	}

	return nil, nil
}
