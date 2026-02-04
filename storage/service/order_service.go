package service

import (
	"fmt"
	"hot-coffee/internal/repository"
	"hot-coffee/models"
	"strings"
)

type OrderService interface {
	CreateOrder(order *models.Order) error
	GetAllOrders() ([]*models.Order, error)
	GetOrderByID(id string) (*models.Order, error)
	UpdateOrder(order *models.Order) error
	DeleteOrder(id string) error
	CloseOrder(id string) error
}

type OrderServiceImpl struct {
	orderRepo     repository.OrderRepository
	menuRepo      repository.MenuRepository
	inventoryRepo repository.InventoryRepository
}

func NewOrderService(orderRepo repository.OrderRepository, menuRepo repository.MenuRepository, inventoryRepo repository.InventoryRepository) *OrderServiceImpl {
	return &OrderServiceImpl{
		orderRepo:     orderRepo,
		menuRepo:      menuRepo,
		inventoryRepo: inventoryRepo,
	}
}

func (s *OrderServiceImpl) CreateOrder(order *models.Order) error {
	// Trim inputs
	order.CustomerName = strings.TrimSpace(order.CustomerName)

	if order.CustomerName == "" {
		return fmt.Errorf("customer_name cannot be empty")
	}

	if len(order.Items) == 0 {
		return fmt.Errorf("order must contain at least one item")
	}

	// Validate all order items
	for _, item := range order.Items {
		item.ProductID = strings.TrimSpace(item.ProductID)

		if item.ProductID == "" {
			return fmt.Errorf("product_id cannot be empty")
		}
		if item.Quantity <= 0 {
			return fmt.Errorf("quantity must be > 0")
		}

		// Ensure menu item exists
		menuItem, err := s.menuRepo.GetByID(item.ProductID)
		if err != nil {
			return fmt.Errorf("menu item '%s' does not exist", item.ProductID)
		}

		// Menu item must have ingredients
		if menuItem == nil || menuItem.Ingredients == nil || len(menuItem.Ingredients) == 0 {
			return fmt.Errorf("menu item '%s' has no ingredients defined", item.ProductID)
		}

		// Ingredient quantities must be valid
		for _, ing := range menuItem.Ingredients {
			if strings.TrimSpace(ing.IngredientID) == "" {
				return fmt.Errorf("ingredient_id in menu item '%s' is invalid", item.ProductID)
			}
			if ing.Quantity <= 0 {
				return fmt.Errorf("ingredient '%s' in menu item '%s' must have quantity > 0",
					ing.IngredientID, item.ProductID)
			}
		}
	}

	// Set initial status
	order.Status = "open"

	return s.orderRepo.Create(order)
}

func (s *OrderServiceImpl) GetAllOrders() ([]*models.Order, error) {
	return s.orderRepo.GetAll()
}

func (s *OrderServiceImpl) GetOrderByID(id string) (*models.Order, error) {
	return s.orderRepo.GetByID(id)
}

func (s *OrderServiceImpl) UpdateOrder(order *models.Order) error {
	order.CustomerName = strings.TrimSpace(order.CustomerName)

	if order.CustomerName == "" {
		return fmt.Errorf("customer_name cannot be empty")
	}
	if len(order.Items) == 0 {
		return fmt.Errorf("order must contain at least one item")
	}

	for _, item := range order.Items {
		item.ProductID = strings.TrimSpace(item.ProductID)

		if item.ProductID == "" {
			return fmt.Errorf("product_id cannot be empty")
		}
		if item.Quantity <= 0 {
			return fmt.Errorf("quantity must be > 0")
		}

		// check menu exists
		menuItem, err := s.menuRepo.GetByID(item.ProductID)
		if err != nil {
			return fmt.Errorf("menu item '%s' does not exist", item.ProductID)
		}
		if len(menuItem.Ingredients) == 0 {
			return fmt.Errorf("menu item '%s' has no ingredients defined", item.ProductID)
		}
	}

	return s.orderRepo.Update(order)
}

func (s *OrderServiceImpl) DeleteOrder(id string) error {
	order, err := s.orderRepo.GetByID(id)
	if err != nil {
		return err
	}
	if order.Status == "closed" {
		return fmt.Errorf("cannot delete closed order")
	}
	return s.orderRepo.Delete(id)
}

func (s *OrderServiceImpl) CloseOrder(id string) error {
	// 1. Получить заказ
	order, err := s.orderRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("failed to get order: %v", err)
	}
	if order == nil {
		return fmt.Errorf("order not found")
	}

	// 2. Проверить, что заказ еще не закрыт
	if order.Status == "closed" {
		return fmt.Errorf("order is already closed")
	}

	// Proverka
	for _, item := range order.Items {
		if item.Quantity <= 0 { // ✅ ДОБАВЛЕНО: проверка quantity
			return fmt.Errorf("item '%s' has invalid quantity: %d. Quantity must be > 0",
				item.ProductID, item.Quantity)
		}
	}
	// 3. Собрать все ингредиенты из заказа
	ingredientsNeeded := make(map[string]float64) // ingredient_id -> количество

	for _, item := range order.Items {
		// 3.1. Получить товар из меню
		menuItem, err := s.menuRepo.GetByID(item.ProductID)
		if err != nil {
			return fmt.Errorf("failed to get menu item %s: %v", item.ProductID, err)
		}
		if menuItem == nil {
			return fmt.Errorf("menu item %s not found", item.ProductID)
		}

		// 3.2. Сложить ингредиенты для этого товара
		for _, ingredient := range menuItem.Ingredients {
			// Количество = количество в рецепте × количество заказанных порций
			totalNeeded := ingredient.Quantity * float64(item.Quantity)
			ingredientsNeeded[ingredient.IngredientID] += totalNeeded
		}
	}

	// 4. Проверить, что хватает ингредиентов
	for ingredientID, needed := range ingredientsNeeded {
		// 4.1. Получить ингредиент из инвентаря
		inventoryItem, err := s.inventoryRepo.GetByID(ingredientID)
		if err != nil {
			return fmt.Errorf("failed to get ingredient %s from inventory: %v", ingredientID, err)
		}
		if inventoryItem == nil {
			return fmt.Errorf("ingredient %s not found in inventory", ingredientID)
		}

		// 4.2. Проверить что текущее количество не отрицательное
		if inventoryItem.Quantity < 0 {
			return fmt.Errorf("inventory for %s is already negative: %.2f %s",
				inventoryItem.Name, inventoryItem.Quantity, inventoryItem.Unit)
		}

		// 4.3. Проверить что хватит после вычитания
		if inventoryItem.Quantity < needed {
			return fmt.Errorf("insufficient inventory for %s. Required: %.2f %s, Available: %.2f %s",
				inventoryItem.Name,
				needed, inventoryItem.Unit,
				inventoryItem.Quantity, inventoryItem.Unit)
		}
	}

	// 5. Вычесть ингредиенты из инвентаря
	for ingredientID, needed := range ingredientsNeeded {
		inventoryItem, _ := s.inventoryRepo.GetByID(ingredientID)
		if inventoryItem != nil {
			// ПРОВЕРЯЕМ что после вычитания не будет отрицательным
			newQuantity := inventoryItem.Quantity - needed

			if newQuantity < 0 {
				// Это не должно происходить, так как мы уже проверили выше
				// Но на всякий случай
				return fmt.Errorf("would result in negative inventory for %s. Would be: %.2f %s",
					inventoryItem.Name, newQuantity, inventoryItem.Unit)
			}

			inventoryItem.Quantity -= needed

			// Обновить ингредиент в инвентаре
			if err := s.inventoryRepo.Update(inventoryItem); err != nil {
				return fmt.Errorf("failed to update ingredient %s: %v", ingredientID, err)
			}
		}
	}

	// 6. Изменить статус заказа
	order.Status = "closed"

	// 7. Сохранить обновленный заказ
	if err := s.orderRepo.Update(order); err != nil {
		return fmt.Errorf("failed to update order status: %v", err)
	}

	return nil
}
