package service

import (
	"fmt"
	"hot-coffee/internal/repository"
	"hot-coffee/models"
	"strings"
)

type InventoryService interface {
	CreateInventoryItem(item *models.InventoryItem) error
	GetAllInventoryItems() ([]*models.InventoryItem, error)
	GetInventoryItemByID(id string) (*models.InventoryItem, error)
	UpdateInventoryItem(item *models.InventoryItem) error
	DeleteInventoryItem(id string) error
}

type InventoryServiceImpl struct {
	inventoryRepo repository.InventoryRepository
}

func NewInventoryService(inventoryRepo repository.InventoryRepository) *InventoryServiceImpl {
	return &InventoryServiceImpl{inventoryRepo: inventoryRepo}
}

func (s *InventoryServiceImpl) CreateInventoryItem(item *models.InventoryItem) error {
	item.IngredientID = strings.TrimSpace(item.IngredientID)
	item.Name = strings.TrimSpace(item.Name)
	item.Unit = strings.TrimSpace(item.Unit)

	if item.IngredientID == "" {
		return fmt.Errorf("ingredient_id cannot be empty")
	}

	if item.Name == "" {
		return fmt.Errorf("ingredient name cannot be empty")
	}

	if item.Quantity <= 0 {
		return fmt.Errorf("quantity must be greater than 0")
	}

	if item.Unit == "" {
		return fmt.Errorf("unit cannot be empty")
	}
	oldItem, err := s.inventoryRepo.GetByID(item.IngredientID)
	if err != nil {
		return fmt.Errorf("Faild to check if item exist")
	}
	if oldItem == nil {
		return s.inventoryRepo.Create(item)
	}

	oldItem.Quantity += item.Quantity

	return s.UpdateInventoryItem(oldItem)
}

func (s *InventoryServiceImpl) GetAllInventoryItems() ([]*models.InventoryItem, error) {
	return s.inventoryRepo.GetAll()
}

func (s *InventoryServiceImpl) GetInventoryItemByID(id string) (*models.InventoryItem, error) {
	return s.inventoryRepo.GetByID(id)
}

func (s *InventoryServiceImpl) UpdateInventoryItem(item *models.InventoryItem) error {
	item.IngredientID = strings.TrimSpace(item.IngredientID)
	item.Name = strings.TrimSpace(item.Name)
	item.Unit = strings.TrimSpace(item.Unit)

	if item.IngredientID == "" {
		return fmt.Errorf("ingredient_id cannot be empty")
	}

	if item.Name == "" {
		return fmt.Errorf("ingredient name cannot be empty")
	}

	if item.Quantity <= 0 {
		return fmt.Errorf("quantity must be greater than 0")
	}

	if item.Unit == "" {
		return fmt.Errorf("unit cannot be empty")
	}
	return s.inventoryRepo.Update(item)
}

func (s *InventoryServiceImpl) DeleteInventoryItem(id string) error {
	return s.inventoryRepo.Delete(id)
}
