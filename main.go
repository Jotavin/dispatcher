package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type WebhookDispatcher struct {
	DestinationURL string `json:"destination_url"`
	Payload json.RawMessage `json:"payload"`
	Status string `json:"status"`
}

type Webhook struct {
	ID uint `gorm:"primaryKey"`
	DestinationURL string `json:"not null"`
	Payload json.RawMessage `gorm:"type:jsonb;not null"`
	Status string `gorm:"default:pending"`
	Attempts int `gorm:"default:0"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func main(){
	http.HandleFunc("/v1/dispatcher", func(w http.ResponseWriter, r *http.Request) {
		// Validating request
		if r.Method != http.MethodPost {
			http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
			fmt.Println(r.Response.StatusCode)
			return
		}
		
		// Getting request Data
		var req WebhookDispatcher
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
			return
		}
		defer r.Body.Close()
		
		// Validating Data
		if req.DestinationURL == "" || req.Payload == nil {
			http.Error(w, "Missing required fields", http.StatusBadRequest)
			return
		}

		// TODO: Save in postgres


		// Responding to the client
		w.Header().Set("Contet-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"webhook": "accepted",
			"created_at": time.Now(),
		})

		fmt.Println(req)
	})


	log.Fatal(http.ListenAndServe(":8080", nil))
}