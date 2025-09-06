package models

import (
	"time"
)

// WebhookConfig represents a webhook configuration
type WebhookConfig struct {
	ID        uint      `json:"id"`
	UserID    uint      `json:"user_id"`
	Name      string    `json:"name"`
	EventType string    `json:"event_type"`
	URL       string    `json:"url"`
	Secret    string    `json:"secret"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// WebhookEventType defines the types of webhook events
const (
	WebhookEventDeliveryReport = "delivery_report"
	WebhookEventInboundMessage = "inbound_message"
	WebhookEventOutboundMessage = "outbound_message"
)

// WebhookStatus defines the status of webhook delivery attempts
const (
	WebhookStatusPending = "pending"
	WebhookStatusSuccess = "success"
	WebhookStatusFailed  = "failed"
)
