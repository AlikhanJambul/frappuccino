package models

type OrderItemReport struct {
	Period       string         `json:"period"`
	Month        string         `json:"month,omitempty"`
	Year         string         `json:"year,omitempty"`
	OrderedItems map[string]int `json:"orderedItems"`
	// Count  int    `json:"count"`
}
