package models

type SearchPeriod struct {
	Period string `json:"period"`
	Month  string `json:"month"`
	Year   string `json:"year"`

	OrderedItems []map[string]int `json:"orderedItems"`
}
