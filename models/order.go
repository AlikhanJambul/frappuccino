package models

import "encoding/json"

type Order struct {
	Id           int         `json:"order_id,omitempty"`
	TotalAmount  float64     `json:"total_amount"`
	CustomerName string      `json:"customer_name"`
	Items        []OrderItem `json:"items"`
	Status       string      `json:"status"`
	CreatedAt    string      `json:"created_at"`
	UpdatedAt    string      `json:"updated_at"`
}

type OrderItem struct {
	OrderId       int             `json:"id,omitempty"`
	ProductID     int             `json:"product_id"`
	Quantity      int             `json:"quantity"`
	CustomOptions json.RawMessage `json:"custom_options,omitempty"`
	Warnings      []string        `json:"warnings,omitempty"`
}

type CustomOption struct {
	ExtraHot   bool `json:"extra_hot"`
	ExtraSugar bool `json:"extra_sugar"`
	ToGo       bool `json:"to_go"`
}

type BulkOrderRequest struct {
	Orders []Order `json:"orders"`
}

type ProcessedOrder struct {
	ID           int     `json:"order_id"`
	CustomerName string  `json:"customer_name"`
	Status       string  `json:"status"`
	TotalAmount  float64 `json:"total,omitempty"`
	Reason       string  `json:"reason,omitempty"`
}

type InventoryUpdate struct {
	IngredientID int     `json:"ingredient_id"`
	Name         string  `json:"name"`
	QuantityUsed float64 `json:"quantity_used"`
	Remaining    float64 `json:"remaining"`
}

type BulkOrderResponse struct {
	ProcessedOrders []ProcessedOrder `json:"processed_orders"`
	Summary         struct {
		TotalOrders      int               `json:"total_orders"`
		Accepted         int               `json:"accepted"`
		Rejected         int               `json:"rejected"`
		TotalRevenue     float64           `json:"total_revenue"`
		InventoryUpdates []InventoryUpdate `json:"inventory_updates"`
	} `json:"summary"`
}
