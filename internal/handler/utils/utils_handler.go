package utils

import (
	"encoding/json"
	"fmt"
	"net/http"

	"frappuccino/internal/errorHandle"
	"frappuccino/models"
)

type Response struct {
	Error       string  `json:"error,omitempty"`
	Message     string  `json:"message,omitempty"`
	TotalSales  float64 `json:"total_sales,omitempty"`
	PopularItem string  `json:"popular_item,omitempty"`
}

type GetListItems struct {
	Menu      []models.MenuItem      `json:"menu,omitempty"`
	Inventory []models.InventoryItem `json:"inventory,omitempty"`
	Orders    []models.Order         `json:"orders,omitempty"`
}

type GetItems struct {
	ItemMenu      *models.MenuItem      `json:"Item_Menu,omitempty"`
	ItemInventory *models.InventoryItem `json:"Item_Inventory,omitempty"`
	ItemOrders    *models.Order         `json:"Item_Orders,omitempty"`
}

func JsonWriter(w http.ResponseWriter, statusCode int, message string, err error) {
	w.Header().Set("Content-Type", "application/json")

	resp := Response{}
	if err != nil {
		statusCode = errorHandle.CheckErrors(err)
		resp.Error = err.Error()
		w.WriteHeader(statusCode)
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			http.Error(w, fmt.Sprintf("Error encoding JSON: %v", err), http.StatusInternalServerError)
		}
		return
	}

	resp.Message = message
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, fmt.Sprintf("Error encoding JSON: %v", err), http.StatusInternalServerError)
	}
}

func JsonWriterListInventory(w http.ResponseWriter, statusCode int, listInventory []models.InventoryItem, listMenu []models.MenuItem, listOrders []models.Order, err error) {
	w.Header().Set("Content-Type", "application/json")

	if err != nil {
		statusCode = errorHandle.CheckErrors(err)
		resp := Response{
			Error: err.Error(),
		}

		w.WriteHeader(statusCode)

		if err := json.NewEncoder(w).Encode(resp); err != nil {
			http.Error(w, fmt.Sprintf("Error encoding JSON: %v", err), http.StatusInternalServerError)
		}
		return
	}
	resp := GetListItems{}

	if listInventory != nil {
		resp.Inventory = listInventory
	} else if listMenu != nil {
		resp.Menu = listMenu
	} else if listOrders != nil {
		resp.Orders = listOrders
	}

	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, fmt.Sprintf("Error encoding JSON: %v", err), http.StatusInternalServerError)
	}
}

func JsonWriterItemForInventory(w http.ResponseWriter, statusCode int, itemInventory *models.InventoryItem, itemMenu *models.MenuItem, itemOrders *models.Order, err error) {
	w.Header().Set("Content-Type", "application/json")

	if err != nil {
		statusCode = errorHandle.CheckErrors(err)
		resp := Response{
			Error: err.Error(),
		}
		w.WriteHeader(statusCode)
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			http.Error(w, fmt.Sprintf("Error encoding JSON: %v", err), http.StatusInternalServerError)
		}
		return
	}

	resp := GetItems{}

	if itemInventory != nil {
		resp.ItemInventory = itemInventory
	} else if itemMenu != nil {
		resp.ItemMenu = itemMenu
	} else if itemOrders != nil {
		resp.ItemOrders = itemOrders
	}

	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, fmt.Sprintf("Error encoding JSON: %v", err), http.StatusInternalServerError)
	}
}

func ResponseInJSON(w http.ResponseWriter, statusCode int, object interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(object); err != nil {
		http.Error(w, `{"error": "Failed to encode JSON"}`, http.StatusInternalServerError)
	}
}
