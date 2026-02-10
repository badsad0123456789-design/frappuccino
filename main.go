package main

import (
	"cofe/config"
	"cofe/storage/handler"
	"cofe/storage/repository"
	"cofe/storage/service"
	"log"
	"net/http"
)

func main() {
	// 1. Подключение к БД
	db, err := config.InitDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// 2. Инициализация repositories
	orderRepo := repository.NewPostgresOrderRepository(db)
	menuRepo := repository.NewPostgresMenuRepository(db)
	inventoryRepo := repository.NewPostgresInventoryRepository(db)
	reportRepo := repository.NewPostgresReportRepository(db)

	// 3. Инициализация services
	orderService := service.NewOrderService(db, orderRepo)
	menuService := service.NewMenuService(db, menuRepo)
	inventoryService := service.NewInventoryService(db, inventoryRepo)
	reportService := service.NewReportService(db, reportRepo, orderService)

	// 4. Инициализация handlers
	orderHandler := handler.NewOrderHandler(orderService)
	menuHandler := handler.NewMenuHandler(menuService)
	inventoryHandler := handler.NewInventoryHandler(inventoryService)
	reportHandler := handler.NewReportHandler(reportService)

	// 5. Роутинг
	// Orders
	http.HandleFunc("/orders", orderHandler.HandleOrders)
	http.HandleFunc("/orders/", orderHandler.HandleOrderByID)
	http.HandleFunc("/orders/numberOfOrderedItems", reportHandler.NumberOfOrderedItems)
	http.HandleFunc("/orders/batch-process", reportHandler.BatchProcess)

	// Menu
	http.HandleFunc("/menu", menuHandler.HandleMenu)
	http.HandleFunc("/menu/", menuHandler.HandleMenuByID)

	// Inventory
	http.HandleFunc("/inventory", inventoryHandler.HandleInventory)
	http.HandleFunc("/inventory/", inventoryHandler.HandleInventoryByID)
	http.HandleFunc("/inventory/getLeftOvers", inventoryHandler.GetLeftOvers)

	// Reports
	http.HandleFunc("/reports/search", reportHandler.FullTextSearch)
	http.HandleFunc("/reports/total-sales", reportHandler.TotalSales)
	http.HandleFunc("/reports/popular-items", reportHandler.PopularItems)
	http.HandleFunc("/orderedItemsByPeriod", reportHandler.OrderedItemsByPeriod)

	// 6. Запуск сервера
	log.Println("Server starting on :8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
