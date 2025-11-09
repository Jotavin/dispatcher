package main

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Webhook struct {
    ID             uint            `gorm:"primaryKey"`
    DestinationURL string          `gorm:"not null"`
    Payload        json.RawMessage `gorm:"type:jsonb;not null"`
    Status         string          `gorm:"default:pending"`
    Attempts       int             `gorm:"default:0"`
    CreatedAt      time.Time
    UpdatedAt      time.Time
}

var db *gorm.DB

func main(){

	dsn := "host=localhost user=postgres password=admin dbname=dispatcher port=5432 sslmode=disable"

	var err error
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect:", err)
	}

	log.Println("✅ Worker connected to Postgres!")
	log.Println("✅ Starting polling loop (ever 5 seconds)...")

	for {
		ProcessWebhooks()
		time.Sleep(5 * time.Second)
	}

}

func ProcessWebhooks() {
	var webhooks []Webhook
	result := db.Where("status = ?", "pending").Order("created_at ASC").Limit(10).Find(&webhooks)

	if result.Error != nil {
		log.Println("Error fetching webhooks:", result.Error)
		return
	}

	if len(webhooks) == 0 {
		log.Println("No pending webhooks")
		return
	}

 	log.Printf("Found %d pending webhooks\n", len(webhooks))

	for _, webhook := range webhooks {
		sendWebHook(webhook)
	}
}

func sendWebHook(webhook Webhook) {
	log.Printf("Sending webhook ID=%d to %s\n", webhook.ID, webhook.DestinationURL)

	resp, err := http.Post(
		webhook.DestinationURL,
		"application/json",
		bytes.NewBuffer(webhook.Payload),
	)

	if err != nil {
		log.Printf("❌ Failed to send webhook ID=%d: %v", webhook.ID, err)

		db.Model(&Webhook{}).Where("id = ?", webhook.ID).
			Update("attempts", gorm.Expr("attempts + 1"))

		return
	}

	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		log.Printf("✅ Webhook ID=%d sent successfully (status %d)\n", webhook.ID, resp.StatusCode)
		
		db.Model(&Webhook{}).Where("id = ?", webhook.ID).
			Update("status", "sent")
	} else {
		log.Printf("❌ Webhook ID=%d failed with status %d\n", webhook.ID, resp.StatusCode)

		db.Model(&Webhook{}).Where("id = ?", webhook.ID).
			Update("attempts", gorm.Expr("attempts + 1"))
	}
}