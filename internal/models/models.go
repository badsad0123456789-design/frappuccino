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
	UpdatedAt    time.Time   `json:"updated_at"`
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

// Inventory - main inventory structure
type Inventory struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Quantity    float64   `json:"quantity"`
	Unit        string    `json:"unit"`
	LastUpdated time.Time `json:"last_updated"`
}

// InventoryItem - for pagination responses
type InventoryItem struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Quantity    float64   `json:"quantity"`
	Unit        string    `json:"unit"`
	LastUpdated time.Time `json:"last_updated"`
}

// Response structures for endpoints
type LeftoversResponse struct {
	CurrentPage int             `json:"current_page"`
	HasNextPage bool            `json:"has_next_page"`
	PageSize    int             `json:"page_size"`
	TotalPages  int             `json:"total_pages"`
	Data        []InventoryItem `json:"data"`
}

type SearchResponse struct {
	MenuItems    []SearchMenuItem `json:"menu_items"`
	Orders       []SearchOrder    `json:"orders"`
	TotalMatches int              `json:"total_matches"`
}

type SearchMenuItem struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Relevance   float64 `json:"relevance"`
}

type SearchOrder struct {
	ID           int      `json:"id"`
	CustomerName string   `json:"customer_name"`
	Items        []string `json:"items"`
	Total        float64  `json:"total"`
	Relevance    float64  `json:"relevance"`
}

type PeriodResponse struct {
	Period       string           `json:"period"`
	Month        string           `json:"month,omitempty"`
	Year         string           `json:"year,omitempty"`
	OrderedItems []map[string]int `json:"ordered_items"`
}

type BatchResponse struct {
	ProcessedOrders []*ProcessedOrder `json:"processed_orders"`
	Summary         *BatchSummary     `json:"summary"`
}

type ProcessedOrder struct {
	OrderID      int     `json:"order_id,omitempty"`
	CustomerName string  `json:"customer_name"`
	Status       string  `json:"status"`
	Total        float64 `json:"total,omitempty"`
	Reason       string  `json:"reason,omitempty"`
}

type BatchSummary struct {
	TotalOrders      int               `json:"total_orders"`
	Accepted         int               `json:"accepted"`
	Rejected         int               `json:"rejected"`
	TotalRevenue     float64           `json:"total_revenue"`
	InventoryUpdates []InventoryUpdate `json:"inventory_updates"`
}

type InventoryUpdate struct {
	IngredientID int     `json:"ingredient_id"`
	Name         string  `json:"name"`
	QuantityUsed float64 `json:"quantity_used"`
	Remaining    float64 `json:"remaining"`
}
