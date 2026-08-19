package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type StockItem struct {
	Item     string `json:"item"`
	Quantity int    `json:"quantity"`
}

var (
	cachedStock   map[string]int
	cacheMutex    sync.Mutex
	lastPollError string
	lastPollOK    bool
)

func pollWarehouse() {
	resp, err := http.Get("http://localhost:8081/stock")
	if err != nil {
		recordPollFailure(fmt.Sprintf("warehouse unreachable: %v", err))
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		recordPollFailure(fmt.Sprintf("warehouse returned status %d", resp.StatusCode))
		return
	}

	var items []StockItem
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		recordPollFailure(fmt.Sprintf("bad response from warehouse: %v", err))
		return
	}

	newCache := make(map[string]int)
	for _, item := range items {
		newCache[item.Item] = item.Quantity
	}

	cacheMutex.Lock()
	cachedStock = newCache
	lastPollOK = true
	lastPollError = ""
	cacheMutex.Unlock()

	fmt.Println("Polled warehouse, cached:", newCache)
}

func recordPollFailure(msg string) {
	cacheMutex.Lock()
	lastPollOK = false
	lastPollError = msg
	cacheMutex.Unlock()
	fmt.Println("Poll failed:", msg)
}

func startPolling() {
	pollWarehouse() // poll once immediately on startup
	ticker := time.NewTicker(5 * time.Minute)
	for range ticker.C {
		pollWarehouse()
	}
}

func queryHandler(w http.ResponseWriter, r *http.Request) {
	itemName := r.URL.Query().Get("item")

	cacheMutex.Lock()
	defer cacheMutex.Unlock()

	w.Header().Set("Content-Type", "application/json")

	// No successful poll yet, or the cache is empty because of a failure
	if !lastPollOK && cachedStock == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]string{
			"error":  "no data available yet",
			"detail": lastPollError,
		})
		return
	}

	if itemName == "" {
		json.NewEncoder(w).Encode(cachedStock)
		return
	}

	quantity, found := cachedStock[itemName]
	if !found {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "item not found"})
		return
	}
	json.NewEncoder(w).Encode(StockItem{Item: itemName, Quantity: quantity})
}

func main() {
	go startPolling()

	http.HandleFunc("/query", queryHandler)
	fmt.Println("Sync service running on http://localhost:8082/query")
	http.ListenAndServe(":8082", nil)
}