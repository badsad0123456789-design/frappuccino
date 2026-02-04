package service

import (
	"fmt"
	"hot-coffee/internal/repository"
	"hot-coffee/models"
	"strings"
)

type MenuService interface {
	CreateMenuItem(item *models.MenuItem) error
	GetAllMenuItems() ([]*models.MenuItem, error)
	GetMenuItemByID(id string) (*models.MenuItem, error)
	UpdateMenuItem(item *models.MenuItem) error
	DeleteMenuItem(id string) error
}

type MenuServiceImpl struct {
	menuRepo      repository.MenuRepository
	inventoryRepo repository.InventoryRepository
}

func NewMenuService(menuRepo repository.MenuRepository, inventoryRepo repository.InventoryRepository) *MenuServiceImpl {
	return &MenuServiceImpl{
		menuRepo:      menuRepo,
		inventoryRepo: inventoryRepo,
	}
}

func (s *MenuServiceImpl) CreateMenuItem(item *models.MenuItem) error {
	// --- VALIDATION START ---
	item.ID = strings.TrimSpace(item.ID)
	item.Name = strings.TrimSpace(item.Name)
	item.Description = strings.TrimSpace(item.Description)

	if item.ID == "" {
		return fmt.Errorf("product_id cannot be empty")
	}
	if item.Name == "" {
		return fmt.Errorf("name cannot be empty")
	}
	if item.Price <= 0 {
		return fmt.Errorf("price must be greater than 0")
	}
	if len(item.Ingredients) == 0 {
		return fmt.Errorf("menu item must contain at least one ingredient")
	}

	for _, ing := range item.Ingredients {
		if strings.TrimSpace(ing.IngredientID) == "" {
			return fmt.Errorf("ingredient_id cannot be empty")
		}
		if ing.Quantity <= 0 {
			return fmt.Errorf("ingredient quantity must be > 0")
		}

		// ensure ingredient exists in inventory
		_, err := s.inventoryRepo.GetByID(ing.IngredientID)
		if err != nil {
			return fmt.Errorf("ingredient '%s' does not exist in inventory", ing.IngredientID)
		}
	}
	// --- VALIDATION END ---

	return s.menuRepo.Create(item)
}

func (s *MenuServiceImpl) GetAllMenuItems() ([]*models.MenuItem, error) {
	return s.menuRepo.GetAll()
}

func (s *MenuServiceImpl) GetMenuItemByID(id string) (*models.MenuItem, error) {
	return s.menuRepo.GetByID(id)
}

func (s *MenuServiceImpl) UpdateMenuItem(item *models.MenuItem) error {
	// --- SAME VALIDATION AS CREATE ---

	item.ID = strings.TrimSpace(item.ID)
	item.Name = strings.TrimSpace(item.Name)
	item.Description = strings.TrimSpace(item.Description)

	if item.ID == "" {
		return fmt.Errorf("product_id cannot be empty")
	}
	if item.Name == "" {
		return fmt.Errorf("name cannot be empty")
	}
	if item.Price <= 0 {
		return fmt.Errorf("price must be greater than 0")
	}
	if len(item.Ingredients) == 0 {
		return fmt.Errorf("menu item must contain at least one ingredient")
	}

	for _, ing := range item.Ingredients {
		if strings.TrimSpace(ing.IngredientID) == "" {
			return fmt.Errorf("ingredient_id cannot be empty")
		}
		if ing.Quantity <= 0 {
			return fmt.Errorf("ingredient quantity must be > 0")
		}

		_, err := s.inventoryRepo.GetByID(ing.IngredientID)
		if err != nil {
			return fmt.Errorf("ingredient '%s' does not exist in inventory", ing.IngredientID)
		}
	}

	// --- END VALIDATION ---

	return s.menuRepo.Update(item)
}

func (s *MenuServiceImpl) DeleteMenuItem(id string) error {
	return s.menuRepo.Delete(id)
}
