package main

import (
	"log"
	"net/http"

	"cofe/config"
	"cofe/storage/handler"
	"cofe/storage/repository"
	"cofe/storage/service"
)

func main() {
	// 1. Connect to database
	db, err := config.InitDB()
	if err != nil {
		log.Fatal("Failed to connect to database: ", err)
	}
	defer db.Close()

	// 2. Initialize repositories
	orderRepo := repository.NewPostgresOrderRepository(db)
	menuRepo := repository.NewPostgresMenuRepository(db)
	inventoryRepo := repository.NewPostgresInventoryRepository(db)
	reportRepo := repository.NewPostgresReportRepository(db)

	// 3. Initialize services
	orderService := service.NewOrderService(db, orderRepo)
	menuService := service.NewMenuService(db, menuRepo)
	inventoryService := service.NewInventoryService(db, inventoryRepo)
	reportService := service.NewReportService(db, reportRepo, orderService)

	// 4. Initialize handlers
	orderHandler := handler.NewOrderHandler(orderService)
	menuHandler := handler.NewMenuHandler(menuService)
	inventoryHandler := handler.NewInventoryHandler(inventoryService)
	reportHandler := handler.NewReportHandler(reportService)

	// 5. Routing
	// Orders
	http.HandleFunc("/orders", orderHandler.HandleOrders)
	http.HandleFunc("/orders/", orderHandler.HandleOrderByID)
	http.HandleFunc("/orders/numberOfOrderedItems", reportHandler.GetNumberOfOrderedItems)
	http.HandleFunc("/orders/batch-process", reportHandler.BatchProcessOrders)

	// Menu
	http.HandleFunc("/menu", menuHandler.HandleMenu)
	http.HandleFunc("/menu/", menuHandler.HandleMenuByID)

	// Inventory
	http.HandleFunc("/inventory", inventoryHandler.HandleInventory)
	http.HandleFunc("/inventory/", inventoryHandler.HandleInventoryByID)
	http.HandleFunc("/inventory/getLeftOvers", inventoryHandler.GetLeftovers)

	// Reports
	http.HandleFunc("/reports/search", reportHandler.FullTextSearch)
	http.HandleFunc("/reports/total-sales", reportHandler.GetTotalSales)
	http.HandleFunc("/reports/popular-items", reportHandler.GetPopularItems)
	http.HandleFunc("/orderedItemsByPeriod", reportHandler.GetOrderedItemsByPeriod)

	// 6. Start server
	log.Println("Server starting on :8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
