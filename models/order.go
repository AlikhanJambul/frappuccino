package models

import "encoding/json"

type Order struct {
	Id           int         `json:"order_id,omitempty"`
	TotalAmount  int         `json:"total_amount"`
	CustomerName string      `json:"customer_name"`
	Items        []OrderItem `json:"items"`
	Status       string      `json:"status"`
	CreatedAt    string      `json:"created_at"`
	UpdatedAt    string      `json:"updated_at"`
}

type OrderItem struct {
	OrderId       int             `json:"id"`
	ProductID     string          `json:"product_id"`
	Quantity      int             `json:"quantity"`
	CustomOptions json.RawMessage `json:"custom_options"` // jsonB type in db
	Warnings      []string        `json:"warnings"`       // array type in db
}

type CustomOption struct {
	ExtraHot   bool `json:"extra_hot"`
	ExtraSugar bool `json:"extra_sugar"`
	ToGo       bool `json:"to_go"`
}
