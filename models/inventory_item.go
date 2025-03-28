package models

type InventoryItem struct {
	Id       int     `json:"ingredient_id,omitempty"`
	Name     string  `json:"name"`
	Quantity float64 `json:"quantity"`
	Unit     string  `json:"unit"`
}
