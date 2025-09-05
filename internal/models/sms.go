package models

import (
	"time"
)

// SMS status constants
const (
	SMSStatusPending    = "pending"
	SMSStatusSent       = "sent"
	SMSStatusDelivered  = "delivered"
	SMSStatusFailed     = "failed"
	SMSStatusUndelivered = "undelivered"
)

// SendSMSRequest represents a request to send an SMS message
type SendSMSRequest struct {
	To          string `json:"to"`           // Recipient phone number in E.164 format
	From        string `json:"from"`         // Sender phone number or alphanumeric ID
	Message     string `json:"message"`      // Message content
	CallbackURL string `json:"callback_url"` // Optional URL for delivery status callbacks
}

// SendSMSResponse represents a response to a send SMS request
type SendSMSResponse struct {
	ID          string    `json:"id"`           // Unique message ID
	Status      string    `json:"status"`       // Current message status
	To          string    `json:"to"`           // Recipient phone number
	From        string    `json:"from"`         // Sender phone number or ID
	CreatedAt   time.Time `json:"created_at"`   // Time the message was created
	UpdatedAt   time.Time `json:"updated_at"`   // Time the message was last updated
	ScheduledAt time.Time `json:"scheduled_at"` // Time the message is scheduled to be sent (if applicable)
}

// SendBulkSMSRequest represents a request to send multiple SMS messages
type SendBulkSMSRequest struct {
	From        string   `json:"from"`         // Sender phone number or alphanumeric ID
	To          []string `json:"to"`           // List of recipient phone numbers
	Message     string   `json:"message"`      // Message content
	CallbackURL string   `json:"callback_url"` // Optional URL for delivery status callbacks
}

// SendBulkSMSResponse represents a response to a send bulk SMS request
type SendBulkSMSResponse struct {
	BulkID      string           `json:"bulk_id"`      // Unique bulk message ID
	MessageCount int              `json:"message_count"` // Number of messages in the bulk
	Messages    []SendSMSResponse `json:"messages"`    // Individual message details
	CreatedAt   time.Time        `json:"created_at"`   // Time the bulk message was created
}

// SMSStatusRequest represents a request to get the status of an SMS message
type SMSStatusRequest struct {
	ID string `json:"id"` // Message ID
}

// SMSStatusResponse represents a response to an SMS status request
type SMSStatusResponse struct {
	ID        string    `json:"id"`         // Message ID
	Status    string    `json:"status"`     // Current message status
	To        string    `json:"to"`         // Recipient phone number
	From      string    `json:"from"`       // Sender phone number or ID
	CreatedAt time.Time `json:"created_at"` // Time the message was created
	UpdatedAt time.Time `json:"updated_at"` // Time the message was last updated
	DeliveredAt *time.Time `json:"delivered_at,omitempty"` // Time the message was delivered (if applicable)
	FailedAt   *time.Time `json:"failed_at,omitempty"`   // Time the message failed (if applicable)
	ErrorCode  *string    `json:"error_code,omitempty"`  // Error code (if applicable)
	ErrorMessage *string  `json:"error_message,omitempty"` // Error message (if applicable)
}

// SMSHistoryRequest represents a request to get SMS history
type SMSHistoryRequest struct {
	From      *time.Time `json:"from,omitempty"`      // Start date for filtering
	To        *time.Time `json:"to,omitempty"`        // End date for filtering
	Status    *string    `json:"status,omitempty"`    // Filter by status
	Sender    *string    `json:"sender,omitempty"`    // Filter by sender
	Recipient *string    `json:"recipient,omitempty"` // Filter by recipient
	Page      int        `json:"page"`                // Page number for pagination
	PageSize  int        `json:"page_size"`           // Page size for pagination
}

// SMSHistoryResponse represents a response to an SMS history request
type SMSHistoryResponse struct {
	Messages   []SMSStatusResponse `json:"messages"`   // List of messages
	TotalCount int                `json:"total_count"` // Total number of messages matching the filters
	Page       int                `json:"page"`        // Current page number
	PageSize   int                `json:"page_size"`   // Current page size
	TotalPages int                `json:"total_pages"` // Total number of pages
}

// DeliveryStatusWebhookPayload represents a delivery status webhook payload
type DeliveryStatusWebhookPayload struct {
	ID          string    `json:"id"`           // Message ID
	Status      string    `json:"status"`       // New message status
	Timestamp   time.Time `json:"timestamp"`    // Time of the status update
	DeliveredAt *time.Time `json:"delivered_at,omitempty"` // Time the message was delivered (if applicable)
	FailedAt    *time.Time `json:"failed_at,omitempty"`    // Time the message failed (if applicable)
	ErrorCode   *string    `json:"error_code,omitempty"`   // Error code (if applicable)
	ErrorMessage *string   `json:"error_message,omitempty"` // Error message (if applicable)
}

// InboundSMSWebhookPayload represents an inbound SMS webhook payload
type InboundSMSWebhookPayload struct {
	ID        string    `json:"id"`         // Message ID
	From      string    `json:"from"`       // Sender phone number
	To        string    `json:"to"`         // Recipient phone number
	Message   string    `json:"message"`    // Message content
	Timestamp time.Time `json:"timestamp"`  // Time the message was received
	Operator  *string   `json:"operator,omitempty"`  // Mobile operator (if available)
	Country   *string   `json:"country,omitempty"`   // Country (if available)
}

// SMS represents an SMS message in the database
type SMS struct {
	ID          string     `json:"id" db:"id"`                     // Unique message ID
	To          string     `json:"to" db:"to"`                     // Recipient phone number
	From        string     `json:"from" db:"from"`                 // Sender phone number or ID
	Message     string     `json:"message" db:"message"`           // Message content
	Status      string     `json:"status" db:"status"`             // Current message status
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`     // Time the message was created
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`     // Time the message was last updated
	DeliveredAt *time.Time `json:"delivered_at" db:"delivered_at"` // Time the message was delivered (if applicable)
	FailedAt    *time.Time `json:"failed_at" db:"failed_at"`       // Time the message failed (if applicable)
	ErrorCode   *string    `json:"error_code" db:"error_code"`     // Error code (if applicable)
	ErrorMessage *string   `json:"error_message" db:"error_message"` // Error message (if applicable)
	BulkID      *string    `json:"bulk_id" db:"bulk_id"`           // Bulk message ID (if part of a bulk send)
}
