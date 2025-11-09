package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

func HandleDispatcher(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req WebhookDispatcher
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if req.DestinationURL == "" || len(req.Payload) == 0 {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	webhookID, err := CreateWebhook(db, req)
	if err != nil {
		log.Println("Error creating webhook:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	log.Printf("✅ Webhook created: ID=%d, Destination=%s\n", webhookID, req.DestinationURL)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":     "accepted",
		"id":         webhookID,
		"created_at": time.Now(),
	})
}
