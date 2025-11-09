package main

import (
	"log"

	"gorm.io/gorm"
)

func CreateWebhook(db *gorm.DB, webhook WebhookDispatcher) (uint, error) {
	data := Webhook{
		DestinationURL: webhook.DestinationURL,
		Payload:        webhook.Payload,
		Status:         "pending",
	}

	result := db.Create(&data)
	if result.Error != nil {
		return 0, result.Error
	}

	log.Printf("✅ Webhook created with ID: %d\n", data.ID)
	return data.ID, nil
}