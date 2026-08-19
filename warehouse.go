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
	item := StockItem{Item: "widget", Quantity: 99}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(item)
}

func main() {
	http.HandleFunc("/stock", stockHandler)
	fmt.Println("Warehouse API running on http://localhost:8081/stock")
	http.ListenAndServe(":8081", nil)
}