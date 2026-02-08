package main

import (
	"log"
	"net/http"

	_ "github.com/lib/pq"
)

func main() {
	db := config.InitDB()
	defer db.close()

	http.HandleFunc("/orders", OrdersHandler)
	http.HandleFunc("/orders/", GetOrderByIDHandler)
	http.HandleFunc("/menu", menuHandler)
	http.HandleFunc("/inventory", inventoryHandler)

	http.HandleFunc("/reports/serach", serachHandler)
	http.HandleFunc("/inventory/getLeftOvers", getLeftOvershandler)

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
