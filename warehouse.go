package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type StockItem struct {
	Item     string `json:"item"`
	Quantity int    `json:"quantity"`
}

func stockHandler(w http.ResponseWriter, r *http.Request) {
	items := []StockItem{
		{Item: "widget", Quantity: 42},
		{Item: "gadget", Quantity: 17},
		{Item: "gizmo", Quantity: 5},
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}

func main() {
	http.HandleFunc("/stock", stockHandler)
	fmt.Println("Warehouse API running on http://localhost:8081/stock")
	http.ListenAndServe(":8081", nil)
}