package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

var (
	cachedStock StockItem
	cacheMutex  sync.Mutex
)

type StockItem struct {
	Item     string `json:"item"`
	Quantity int    `json:"quantity"`
}

func pollWarehouse() {
	resp, err := http.Get("http://localhost:8081/stock")
	if err != nil {
		fmt.Println("Error polling warehouse:", err)
		return
	}
	defer resp.Body.Close()

	var item StockItem
	json.NewDecoder(resp.Body).Decode(&item)

	cacheMutex.Lock()
	cachedStock = item
	cacheMutex.Unlock()

	fmt.Println("Polled warehouse, cached:", item)
}

func startPolling() {
	pollWarehouse() // poll once immediately on startup
	ticker := time.NewTicker(5 * time.Minute)
	for range ticker.C {
		pollWarehouse()
	}
}

func queryHandler(w http.ResponseWriter, r *http.Request) {
	cacheMutex.Lock()
	item := cachedStock
	cacheMutex.Unlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(item)
}



func main() {
	go startPolling()

	http.HandleFunc("/query", queryHandler)
	fmt.Println("Sync service running on http://localhost:8082/query")
	http.ListenAndServe(":8082", nil)
}