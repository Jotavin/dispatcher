package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type WebhookDispatcher struct {
	DestinationURL string `json:"destination_url"`
	Payload json.RawMessage `json:"payload"`
	Status string `json:"status"`
}

type Webhook struct {
	ID uint `gorm:"primaryKey"`
	DestinationURL string `gorm:"not null"`
	Payload json.RawMessage `gorm:"type:jsonb;not null"`
	Status string `gorm:"default:pending"`
	Attempts int `gorm:"default:0"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func main(){

	dsn := "host=localhost user=postgres password=admin dbname=dispatcher port=5432 sslmode=disable"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect:", err)
	}

	fmt.Println("Connected do Postgres! 👌")

	http.HandleFunc("/v1/dispatcher", func(w http.ResponseWriter, r *http.Request) {
		// Validating request
		if r.Method != http.MethodPost {
			http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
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
		webhookID, err := createWebhook(db, req)
		if err != nil {
			log.Println("Error creating webhook:", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		log.Printf("Webhook craeted: ID=%d, Destination=%s\n", webhookID, req.DestinationURL)

		// Responding to the client
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"webhook": "accepted",
			"created_at": time.Now(),
		})

		fmt.Println(req)
	})


	log.Fatal(http.ListenAndServe(":8080", nil))
}

func createWebhook(db *gorm.DB, webhook WebhookDispatcher) (uint, error) {
	data := Webhook{
		DestinationURL: webhook.DestinationURL,
		Payload: webhook.Payload,
		Status: "pending",
	}

	result := db.Create(&data)
	if result.Error != nil {
		log.Println("Error:", result.Error)
		return 0, result.Error
	}

	fmt.Printf("Webhook criado com ID: %d\n", data.ID)
	return data.ID, nil
}