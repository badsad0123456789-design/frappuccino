package service

import (
	"database/sql"
	"fmt"
	"strings"
	"your-project/internal/models"
	"your-project/storage/repository"
)

type MenuService interface {
	CreateMenuItem(item *models.MenuItem) error
	GetAllMenuItems() ([]*models.MenuItem, error)
	GetMenuItemByID(id int) (*models.MenuItem, error)
	UpdateMenuItem(id int, item *models.MenuItem) error
	DeleteMenuItem(id int) error
}

type MenuServiceImpl struct {
	db       *sql.DB
	menuRepo repository.MenuRepository
}

func NewMenuService(db *sql.DB, menuRepo repository.MenuRepository) *MenuServiceImpl {
	return &MenuServiceImpl{
		db:       db,
		menuRepo: menuRepo,
	}
}

func (s *MenuServiceImpl) CreateMenuItem(item *models.MenuItem) error {
	// Валидация
	item.Name = strings.TrimSpace(item.Name)
	if item.Name == "" {
		return fmt.Errorf("name cannot be empty")
	}
	if item.Price <= 0 {
		return fmt.Errorf("price must be > 0")
	}

	return s.menuRepo.Create(item)
}

func (s *MenuServiceImpl) GetAllMenuItems() ([]*models.MenuItem, error) {
	return s.menuRepo.GetAll()
}

func (s *MenuServiceImpl) GetMenuItemByID(id int) (*models.MenuItem, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid menu item id")
	}
	return s.menuRepo.GetByID(id)
}

func (s *MenuServiceImpl) UpdateMenuItem(id int, item *models.MenuItem) error {
	if id <= 0 {
		return fmt.Errorf("invalid menu item id")
	}

	item.Name = strings.TrimSpace(item.Name)
	if item.Name == "" {
		return fmt.Errorf("name cannot be empty")
	}
	if item.Price <= 0 {
		return fmt.Errorf("price must be > 0")
	}

	item.ID = id
	return s.menuRepo.Update(item)
}

func (s *MenuServiceImpl) DeleteMenuItem(id int) error {
	if id <= 0 {
		return fmt.Errorf("invalid menu item id")
	}
	return s.menuRepo.Delete(id)
}
