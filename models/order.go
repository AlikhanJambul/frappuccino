package models

type Order struct {
	Id           int    `json:"order_id,omitempty"`
	CustomerName string `json:"customer_name"`
	// Total_amount float32     `json:"total_amount"`
	Items     []OrderItem `json:"items"`
	Status    string      `json:"status"`
	CreatedAt string      `json:"created_at"`
	// UpdatedAt string       `json:"updated_at"`
}

type OrderItem struct {
	// OrderId int `json:"id"`
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}
