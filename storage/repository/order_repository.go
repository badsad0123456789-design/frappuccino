package repository

import (
	"cofe/internal/models"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type OrderRepository interface {
	Create(order *models.Order) error
	GetAll() ([]*models.Order, error)
	GetByID(id string) (*models.Order, error)
	Update(order *models.Order) error
	Delete(id string) error
}

type JSONOrderRepository struct {
	filePath string
	mu       sync.RWMutex
}

func NewJSONOrderRepository(dataDir string) *JSONOrderRepository {
	return &JSONOrderRepository{
		filePath: filepath.Join(dataDir, "orders.json"),
	}
}

func (r *JSONOrderRepository) load() ([]*models.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	data, err := os.ReadFile(r.filePath)
	if os.IsNotExist(err) {
		return []*models.Order{}, nil
	}
	if err != nil {
		return nil, err
	}

	var orders []*models.Order
	if len(data) == 0 {
		return []*models.Order{}, nil
	}
	if err := json.Unmarshal(data, &orders); err != nil {
		return nil, err
	}
	return orders, nil
}

func (r *JSONOrderRepository) save(orders []*models.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	data, err := json.MarshalIndent(orders, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(r.filePath, data, 0644)
}

func (r *JSONOrderRepository) Create(order *models.Order) error {
	orders, err := r.load()
	if err != nil {
		return err
	}
	orders = append(orders, order)
	return r.save(orders)
}

func (r *JSONOrderRepository) GetAll() ([]*models.Order, error) {
	return r.load()
}

func (r *JSONOrderRepository) GetByID(id string) (*models.Order, error) {
	orders, err := r.load()
	if err != nil {
		return nil, err
	}
	for _, o := range orders {
		if o.ID == id {
			return o, nil
		}
	}
	return nil, nil
}

func (r *JSONOrderRepository) Update(order *models.Order) error {
	orders, err := r.load()
	if err != nil {
		return err
	}
	for i, o := range orders {
		if o.ID == order.ID {
			orders[i] = order
			return r.save(orders)
		}
	}
	return fmt.Errorf("order not found")
}

func (r *JSONOrderRepository) Delete(id string) error {
	orders, err := r.load()
	if err != nil {
		return err
	}
	for i, o := range orders {
		if o.ID == id {
			orders = append(orders[:i], orders[i+1:]...)
			return r.save(orders)
		}
	}
	return fmt.Errorf("order not found")
}

// ШАГ 4: repository/orders.go - SQL запросы
// Функции которые нужны:
// CreateOrder

// INSERT INTO orders
// INSERT INTO order_items
// Использовать транзакции (db.Begin(), tx.Commit(), tx.Rollback())
// Вернуть ID созданного заказа

// GetAllOrders

// SELECT * FROM orders
// JOIN с order_items если нужны детали

// GetOrderByID

// SELECT * FROM orders WHERE id = $1
// JOIN с order_items

// UpdateOrder

// UPDATE orders SET ... WHERE id = $1

// DeleteOrder

// DELETE FROM orders WHERE id = $1

// CloseOrder

// UPDATE orders SET status = 'closed' WHERE id = $1
// Триггер сам обновит инвентарь!
