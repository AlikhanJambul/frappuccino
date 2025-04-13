package main

import (
	"fmt"
	"log/slog"
	"net/http"

	"frappuccino/internal/dal"
	"frappuccino/internal/db"
	"frappuccino/internal/handler"
	"frappuccino/internal/service"
)

func main() {
	psqlDb, err := db.ConnectDb()
	if err != nil {
		slog.Error("Не удалось подключится к бд")
		return
	}

	inventoryRepo := dal.NewInventoryRepository(psqlDb)
	inventoryService := service.NewInventoryService(inventoryRepo)

	menuRepo := dal.NewMenuRepository(psqlDb, inventoryRepo)
	menuService := service.NewMenuService(menuRepo, inventoryRepo)

	orderRepo := dal.NewOrderRepository(psqlDb)
	orderService := service.NewOrderService(orderRepo, menuRepo, inventoryRepo)

	reportRepo := dal.NewReportRepository(psqlDb)
	reportService := service.NewReportService(reportRepo, orderRepo, menuRepo, inventoryRepo)

	mux := handler.NewHandler(reportService, inventoryService, menuService, orderService)

	slog.Info("Server is running port 8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		fmt.Println("Error starting server:", err)
	}
}
