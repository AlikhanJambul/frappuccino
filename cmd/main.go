package main

import (
	"fmt"
	"frappuccino/internal/dal"
	"frappuccino/internal/db"
	"frappuccino/internal/handler"
	"frappuccino/internal/service"
	"log/slog"
	"net/http"
)

func main() {
	psqlDb, err := db.ConnectDb()
	if err != nil {
		slog.Error("Не удалось подключится к бд")
		return
	}

	inventoryRepo := dal.NewInventoryRepository(psqlDb)
	inventoryService := service.NewInventoryService(inventoryRepo)
	inventoryHandler := handler.NewInventoryHandler(inventoryService)

	menuRepo := dal.NewMenuRepository(psqlDb, inventoryRepo)
	menuService := service.NewMenuService(menuRepo, inventoryRepo)
	menuHandler := handler.NewMenuHandler(menuService)

	orderRepo := dal.NewOrderRepository(psqlDb)
	orderService := service.NewOrderService(orderRepo, menuRepo, inventoryRepo)
	orderHandler := handler.NewOrderHandler(orderService)

	http.HandleFunc("POST /menu", menuHandler.CreateNewMenu)
	http.HandleFunc("GET /menu", menuHandler.GetAllMenu)
	http.HandleFunc("GET /menu/{id}", menuHandler.GetItemMenu)
	http.HandleFunc("PUT /menu/{id}", menuHandler.UpdateMenu)
	http.HandleFunc("DELETE /menu/{id}", menuHandler.DeleteItemFromMenu)

	http.HandleFunc("POST /inventory", inventoryHandler.CreateNewInventory)
	http.HandleFunc("GET /inventory", inventoryHandler.GetAllInventory)
	http.HandleFunc("GET /inventory/{id}", inventoryHandler.GetItemInventory)
	http.HandleFunc("PUT /inventory/{id}", inventoryHandler.UpdateInventory)
	http.HandleFunc("DELETE /inventory/{id}", inventoryHandler.DeleteInventory)

	http.HandleFunc("POST /orders", orderHandler.CreateOrder)
	http.HandleFunc("GET /orders", orderHandler.GetAllOrders)
	http.HandleFunc("GET /orders/{id}", orderHandler.GetOrder)
	http.HandleFunc("PUT /orders/{id}", orderHandler.UpdateOrder)
	http.HandleFunc("DELETE /orders/{id}", orderHandler.DeleteOrder)
	http.HandleFunc("POST /orders/{id}/close", orderHandler.StatusClose)

	http.HandleFunc("GET /reports/total-sales", orderHandler.TotalSales)
	http.HandleFunc("GET /reports/popular-items", orderHandler.TheMostPopularItem)

	slog.Info("Server is running port 8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Error starting server:", err)
	}
}
