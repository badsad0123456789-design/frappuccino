package service

import (
	"database/sql"
	"fmt"
	"strings"

	"cofe/internal/models"
	"cofe/storage/repository"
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

// CreateOrder - create order
func (s *OrderServiceImpl) CreateOrder(order *models.Order) error {
	// 1. VALIDATION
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

	// 2. CALCULATE TOTAL AMOUNT
	var totalAmount float64
	for _, item := range order.Items {
		totalAmount += item.PriceAtOrder * float64(item.Quantity)
	}
	order.TotalAmount = totalAmount

	// 3. SET INITIAL STATUS
	order.Status = "open"

	// 4. CREATE IN DB
	// Repository will create order + order_items in transaction
	return s.orderRepo.Create(order)
}

// GetAllOrders - get all orders
func (s *OrderServiceImpl) GetAllOrders() ([]*models.Order, error) {
	return s.orderRepo.GetAll()
}

// GetOrderByID - get order by ID
func (s *OrderServiceImpl) GetOrderByID(id int) (*models.Order, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid order id")
	}
	return s.orderRepo.GetByID(id)
}

// UpdateOrder - update order
func (s *OrderServiceImpl) UpdateOrder(id int, order *models.Order) error {
	// 1. VALIDATION
	if id <= 0 {
		return fmt.Errorf("invalid order id")
	}

	order.CustomerName = strings.TrimSpace(order.CustomerName)
	if order.CustomerName == "" {
		return fmt.Errorf("customer_name cannot be empty")
	}

	// 2. CHECK THAT ORDER EXISTS
	existing, err := s.orderRepo.GetByID(id)
	if err != nil {
		return err
	}
	if existing == nil {
		return fmt.Errorf("order not found")
	}

	// 3. CANNOT UPDATE CLOSED ORDER
	if existing.Status == "closed" {
		return fmt.Errorf("cannot update closed order")
	}

	// 4. UPDATE
	order.ID = id
	return s.orderRepo.Update(order)
}

// DeleteOrder - delete order
func (s *OrderServiceImpl) DeleteOrder(id int) error {
	if id <= 0 {
		return fmt.Errorf("invalid order id")
	}

	// Check that order is not closed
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

// CloseOrder - close order (SIMPLIFIED VERSION!)
func (s *OrderServiceImpl) CloseOrder(id int) error {
	if id <= 0 {
		return fmt.Errorf("invalid order id")
	}

	// 1. Get order
	order, err := s.orderRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("failed to get order: %v", err)
	}
	if order == nil {
		return fmt.Errorf("order not found")
	}

	// 2. Check status
	if order.Status == "closed" {
		return fmt.Errorf("order is already closed")
	}

	// 3. JUST UPDATE STATUS!
	// Database trigger will automatically:
	// - Check if there are enough ingredients
	// - Update inventory
	// - Create record in inventory_transactions
	// - Create record in order_status_history

	err = s.orderRepo.UpdateStatus(id, "closed")
	if err != nil {
		// If trigger throws error (not enough inventory),
		// it will be returned here
		return fmt.Errorf("failed to close order: %v", err)
	}

	return nil
}
