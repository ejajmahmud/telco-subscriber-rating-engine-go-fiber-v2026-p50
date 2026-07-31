package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type StatusResponse struct {
	App       string `json:"app"`
	Category  string `json:"category"`
	Tech      string `json:"tech"`
	Timestamp int64  `json:"timestamp"`
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		resp := StatusResponse{
			App:       "telco-subscriber-rating-engine-go-fiber-v2026-p50",
			Category:  "Telecommunication Billing & Subscriber Hub",
			Tech:      "Go / Fiber Microservice",
			Timestamp: time.Now().Unix(),
		}
		json.NewEncoder(w).Encode(resp)
	})

	fmt.Println("[telco-subscriber-rating-engine-go-fiber-v2026-p50] Go Microservice running on :8080...")
	http.ListenAndServe(":8080", nil)
}
