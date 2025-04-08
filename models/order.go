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
	CustomOptions json.RawMessage `json:"custom_options,omitempty"` // jsonB type in db
	Warnings      []string        `json:"warnings,omitempty"`       // array type in db
}

type CustomOption struct {
	ExtraHot   bool `json:"extra_hot"`
	ExtraSugar bool `json:"extra_sugar"`
	ToGo       bool `json:"to_go"`
}

// 1 100 - 50 - 10 = 40
// 2 100 - 10 - 10 - 10 = 70
// 3 100 - 50 - 50 = 0
