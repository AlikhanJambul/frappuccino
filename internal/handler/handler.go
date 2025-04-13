package handler

import (
	"net/http"

	"frappuccino/internal/service"
)

func NewHandler(reportService service.ReportService, inventoryService service.InventoryService, menuService service.MenuService, orderService service.OrderService) *http.ServeMux {
	mux := http.NewServeMux()

	inventoryHandler := NewInventoryHandler(inventoryService)
	menuHandler := NewMenuHandler(menuService)
	orderHandler := NewOrderHandler(orderService)
	reportHandler := NewReportHandler(reportService)

	mux.HandleFunc("POST /menu", menuHandler.CreateNewMenu)
	mux.HandleFunc("GET /menu", menuHandler.GetAllMenu)
	mux.HandleFunc("GET /menu/{id}", menuHandler.GetItemMenu)
	mux.HandleFunc("PUT /menu/{id}", menuHandler.UpdateMenu)
	mux.HandleFunc("DELETE /menu/{id}", menuHandler.DeleteItemFromMenu)

	mux.HandleFunc("POST /inventory", inventoryHandler.CreateNewInventory)
	mux.HandleFunc("GET /inventory", inventoryHandler.GetAllInventory)
	mux.HandleFunc("GET /inventory/{id}", inventoryHandler.GetItemInventory)
	mux.HandleFunc("PUT /inventory/{id}", inventoryHandler.UpdateInventory)
	mux.HandleFunc("DELETE /inventory/{id}", inventoryHandler.DeleteInventory)
	mux.HandleFunc("GET /inventory/getLeftOvers", inventoryHandler.GetLeftOvers)

	mux.HandleFunc("POST /orders", orderHandler.CreateOrder)
	mux.HandleFunc("GET /orders", orderHandler.GetAllOrders)
	mux.HandleFunc("GET /orders/{id}", orderHandler.GetOrder)
	mux.HandleFunc("PUT /orders/{id}", orderHandler.UpdateOrder)
	mux.HandleFunc("DELETE /orders/{id}", orderHandler.DeleteOrder)
	mux.HandleFunc("POST /orders/{id}/close", orderHandler.StatusClose)
	mux.HandleFunc("GET /orders/numberOfOrderedItems", orderHandler.NumberOfOrderedItems)
	mux.HandleFunc("GET /orders/batch-process", orderHandler.BatchProcess)

	mux.HandleFunc("GET /reports/total-sales", reportHandler.TotalSales)
	mux.HandleFunc("GET /reports/popular-items", reportHandler.TheMostPopularItem)
	mux.HandleFunc("GET /reports/search", reportHandler.Search)
	mux.HandleFunc("GET /orderedItemsByPeriod", reportHandler.orderedItemsByPeriod)

	return mux
}
