package service

import (
	"database/sql"
	"fmt"
	"strings"
	"your-project/internal/models"
	"your-project/storage/repository"
)

type InventoryService interface {
	CreateInventoryItem(item *models.Inventory) error
	GetAllInventory() ([]*models.Inventory, error)
	GetInventoryByID(id int) (*models.Inventory, error)
	UpdateInventory(id int, item *models.Inventory) error
	DeleteInventory(id int) error
	GetLeftovers(sortBy string, page, pageSize int) (*models.LeftoversResponse, error)
}

type InventoryServiceImpl struct {
	db            *sql.DB
	inventoryRepo repository.InventoryRepository
}

func NewInventoryService(db *sql.DB, inventoryRepo repository.InventoryRepository) *InventoryServiceImpl {
	return &InventoryServiceImpl{
		db:            db,
		inventoryRepo: inventoryRepo,
	}
}

func (s *InventoryServiceImpl) CreateInventoryItem(item *models.Inventory) error {
	item.Name = strings.TrimSpace(item.Name)
	if item.Name == "" {
		return fmt.Errorf("name cannot be empty")
	}
	if item.Quantity < 0 {
		return fmt.Errorf("quantity cannot be negative")
	}

	return s.inventoryRepo.Create(item)
}

func (s *InventoryServiceImpl) GetAllInventory() ([]*models.Inventory, error) {
	return s.inventoryRepo.GetAll()
}

func (s *InventoryServiceImpl) GetInventoryByID(id int) (*models.Inventory, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid inventory id")
	}
	return s.inventoryRepo.GetByID(id)
}

func (s *InventoryServiceImpl) UpdateInventory(id int, item *models.Inventory) error {
	if id <= 0 {
		return fmt.Errorf("invalid inventory id")
	}

	item.Name = strings.TrimSpace(item.Name)
	if item.Name == "" {
		return fmt.Errorf("name cannot be empty")
	}
	if item.Quantity < 0 {
		return fmt.Errorf("quantity cannot be negative")
	}

	item.ID = id
	return s.inventoryRepo.Update(item)
}

func (s *InventoryServiceImpl) DeleteInventory(id int) error {
	if id <= 0 {
		return fmt.Errorf("invalid inventory id")
	}
	return s.inventoryRepo.Delete(id)
}

func (s *InventoryServiceImpl) GetLeftovers(sortBy string, page, pageSize int) (*models.LeftoversResponse, error) {
	// Валидация параметров
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if sortBy != "price" && sortBy != "quantity" {
		sortBy = "quantity" // default
	}

	return s.inventoryRepo.GetLeftovers(sortBy, page, pageSize)
}
