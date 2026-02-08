package service

import (
	"database/sql"
	"fmt"
	"strings"
	"your-project/internal/models"    // ← ИСПРАВЬТЕ путь!
	"your-project/storage/repository" // ← ИСПРАВЬТЕ путь!
)

type OrderService interface {
	CreateOrder(order *models.Order) error
	GetAllOrders() ([]*models.Order, error)
	GetOrderByID(id int) (*models.Order, error)
	UpdateOrder(id int, order *models.Order) error
	DeleteOrder(id int) error
	CloseOrder(id int) error
}

type OrderServiceImpl struct {
	db        *sql.DB
	orderRepo repository.OrderRepository
}

func NewOrderService(db *sql.DB, orderRepo repository.OrderRepository) *OrderServiceImpl {
	return &OrderServiceImpl{
		db:        db,
		orderRepo: orderRepo,
	}
}

// CreateOrder - создание заказа
func (s *OrderServiceImpl) CreateOrder(order *models.Order) error {
	// 1. ВАЛИДАЦИЯ
	order.CustomerName = strings.TrimSpace(order.CustomerName)
	if order.CustomerName == "" {
		return fmt.Errorf("customer_name cannot be empty")
	}

	if len(order.Items) == 0 {
		return fmt.Errorf("order must contain at least one item")
	}

	for _, item := range order.Items {
		if item.MenuItemID <= 0 {
			return fmt.Errorf("invalid menu_item_id")
		}
		if item.Quantity <= 0 {
			return fmt.Errorf("quantity must be > 0")
		}
	}

	// 2. ПОДСЧЕТ TOTAL AMOUNT
	var totalAmount float64
	for _, item := range order.Items {
		totalAmount += item.PriceAtOrder * float64(item.Quantity)
	}
	order.TotalAmount = totalAmount

	// 3. УСТАНОВКА НАЧАЛЬНОГО СТАТУСА
	order.Status = "open"

	// 4. СОЗДАНИЕ В БД
	// Repository создаст order + order_items в транзакции
	return s.orderRepo.Create(order)
}

// GetAllOrders - получить все заказы
func (s *OrderServiceImpl) GetAllOrders() ([]*models.Order, error) {
	return s.orderRepo.GetAll()
}

// GetOrderByID - получить заказ по ID
func (s *OrderServiceImpl) GetOrderByID(id int) (*models.Order, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid order id")
	}
	return s.orderRepo.GetByID(id)
}

// UpdateOrder - обновление заказа
func (s *OrderServiceImpl) UpdateOrder(id int, order *models.Order) error {
	// 1. ВАЛИДАЦИЯ
	if id <= 0 {
		return fmt.Errorf("invalid order id")
	}

	order.CustomerName = strings.TrimSpace(order.CustomerName)
	if order.CustomerName == "" {
		return fmt.Errorf("customer_name cannot be empty")
	}

	// 2. ПРОВЕРКА ЧТО ЗАКАЗ СУЩЕСТВУЕТ
	existing, err := s.orderRepo.GetByID(id)
	if err != nil {
		return err
	}
	if existing == nil {
		return fmt.Errorf("order not found")
	}

	// 3. НЕЛЬЗЯ МЕНЯТЬ ЗАКРЫТЫЙ ЗАКАЗ
	if existing.Status == "closed" {
		return fmt.Errorf("cannot update closed order")
	}

	// 4. ОБНОВИТЬ
	order.ID = id
	return s.orderRepo.Update(order)
}

// DeleteOrder - удаление заказа
func (s *OrderServiceImpl) DeleteOrder(id int) error {
	if id <= 0 {
		return fmt.Errorf("invalid order id")
	}

	// Проверить что заказ не закрыт
	order, err := s.orderRepo.GetByID(id)
	if err != nil {
		return err
	}
	if order == nil {
		return fmt.Errorf("order not found")
	}
	if order.Status == "closed" {
		return fmt.Errorf("cannot delete closed order")
	}

	return s.orderRepo.Delete(id)
}

// CloseOrder - закрытие заказа (УПРОЩЕННАЯ ВЕРСИЯ!)
func (s *OrderServiceImpl) CloseOrder(id int) error {
	if id <= 0 {
		return fmt.Errorf("invalid order id")
	}

	// 1. Получить заказ
	order, err := s.orderRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("failed to get order: %v", err)
	}
	if order == nil {
		return fmt.Errorf("order not found")
	}

	// 2. Проверить статус
	if order.Status == "closed" {
		return fmt.Errorf("order is already closed")
	}

	// 3. ПРОСТО ОБНОВИТЬ СТАТУС!
	// Триггер в БД сам:
	// - Проверит хватает ли ингредиентов
	// - Обновит inventory
	// - Создаст запись в inventory_transactions
	// - Создаст запись в order_status_history

	err = s.orderRepo.UpdateStatus(id, "closed")
	if err != nil {
		// Если триггер выбросил ошибку (не хватает inventory),
		// она вернется сюда
		return fmt.Errorf("failed to close order: %v", err)
	}

	return nil
}
