package handler

import (
	"encoding/json"
	"fmt"
	. "frappuccino/internal/handler/utils"
	"frappuccino/internal/service"
	"frappuccino/models"
	"log/slog"
	"net/http"
)

type InventoryHandler struct {
	service service.InventoryService
}

func NewInventoryHandler(service service.InventoryService) *InventoryHandler {
	return &InventoryHandler{
		service: service,
	}
}

func (h *InventoryHandler) CreateNewInventory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	slog.Info("Request CreateNewInventory")

	var inventory models.InventoryItem

	err := json.NewDecoder(r.Body).Decode(&inventory)
	if err != nil {
		slog.Warn(err.Error())

		JsonWriter(w, 500, "", err)
		return
	}

	err = h.service.Create(inventory)
	if err != nil {
		slog.Warn(err.Error())

		JsonWriter(w, 500, "", err)
		return
	}

	JsonWriter(w, 201, "Item added successfully", nil)
}

func (h *InventoryHandler) GetAllInventory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		slog.Warn("Method not allowed")

		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if r.URL.Path != "/inventory" {
		slog.Warn("Method not allowed")

		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	slog.Info("Request GetAllInventory")

	allInventory, err := h.service.GetAll()
	if err != nil {
		slog.Warn(err.Error())

		JsonWriter(w, 500, "", err)
		return
	}

	JsonWriterListInventory(w, 200, allInventory, nil, nil, nil)
}

func (h *InventoryHandler) GetItemInventory(w http.ResponseWriter, r *http.Request) {
	slog.Info("Request GetItemInventory")

	id := r.PathValue("id")

	w.Header().Set("Content-Type", "application/json")

	item, err := h.service.GetItem(id)
	if err != nil {
		slog.Warn(err.Error())

		JsonWriter(w, 500, "", err)
		return
	}

	JsonWriterItemForInventory(w, 200, &item, nil, nil, nil)
}

func (h *InventoryHandler) UpdateInventory(w http.ResponseWriter, r *http.Request) {
	slog.Info("Request UpdateInventory")

	var newInventory models.InventoryItem

	id := r.PathValue("id")

	w.Header().Set("Content-Type", "application/json")

	err := json.NewDecoder(r.Body).Decode(&newInventory)
	if err != nil {
		slog.Warn(err.Error())

		JsonWriter(w, 500, "", err)
		return
	}

	err = h.service.Update(newInventory, id)
	if err != nil {
		slog.Warn(err.Error())

		JsonWriter(w, 500, "", err)
		return
	}

	JsonWriter(w, 201, "Item updated successfully", nil)
}

func (h *InventoryHandler) DeleteInventory(w http.ResponseWriter, r *http.Request) {
	slog.Info("Request DeleteInventory")

	id := r.PathValue("id")

	w.Header().Set("Content-Type", "application/json")

	err := h.service.Delete(id)
	if err != nil {
		slog.Warn(err.Error())

		JsonWriter(w, 500, "", err)
		return
	}

	JsonWriter(w, 200, "Item deleted successfully", nil)
}

func TotalSalesAndPopularItemResponse(w http.ResponseWriter, statusCode int, sum float64, popularItem string) {
	w.Header().Set("Content-Type", "application/json")

	resp := Response{}

	if sum == 0 {
		resp.PopularItem = popularItem
	} else {
		resp.TotalSales = sum
	}

	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, fmt.Sprintf("Error encoding JSON: %v", err), http.StatusInternalServerError)
	}
}
