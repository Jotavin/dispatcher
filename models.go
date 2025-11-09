package main

import (
	"encoding/json"
	"time"
)

type WebhookDispatcher struct {
	DestinationURL string          `json:"destination_url"`
	Payload        json.RawMessage `json:"payload"`
}

type Webhook struct {
	ID             uint            `gorm:"primaryKey"`
	DestinationURL string          `gorm:"not null"`
	Payload        json.RawMessage `gorm:"type:jsonb;not null"`
	Status         string          `gorm:"default:pending"`
	Attempts       int             `gorm:"default:0"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}