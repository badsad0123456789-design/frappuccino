package models

import (
	"encoding/json"
	"time"
)

type MenuItem struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Price       float64  `json:"price"`
	Category    string   `json:"category"`
	Tags        []string `json:"tags"`
	IsAvailable bool     `json:"is_available"`
}

type Order struct {
	ID           int         `json:"id"`
	CustomerName string      `json:"customer_name"`
	Status       string      `json:"status"`
	TotalAmount  float64     `json:"total_amount"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdateAt     time.Time   `json:"updated_at"`
	Items        []OrderItem `json:"items"`
}

type OrderItem struct {
	ID            int             `json:"id"`
	OrderID       int             `json:"order_id"`
	MenuItemID    int             `json:"menu_item_id"`
	Quantity      int             `json:"quantity"`
	PriceAtOrder  float64         `json:"price_at_order"`
	Customization json.RawMessage `json:"customization"`
}

type Inventory struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Quantity    int       `json:"quantity"`
	Unit        string    `json:"unit`
	LastUpdated time.Time `json:"last_updated`
}
