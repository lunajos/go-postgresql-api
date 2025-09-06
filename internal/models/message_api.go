package models

import (
	"time"
)

// Channel types
const (
	ChannelSMS = "sms"
	ChannelMMS = "mms"
	ChannelWhatsApp = "whatsapp"
)

// SendMessageRequest represents a request to send a message through the Message API
type SendMessageRequest struct {
	To          string            `json:"to"`                     // Recipient phone number in E.164 format
	From        string            `json:"from"`                   // Sender phone number or alphanumeric ID
	Channel     string            `json:"channel"`                // Message channel (sms, mms, whatsapp)
	Content     MessageContent    `json:"content"`                // Message content
	Options     *MessageOptions   `json:"options,omitempty"`      // Optional message options
	Attachments []MessageAttachment `json:"attachments,omitempty"` // Message attachments (for MMS)
}

// MessageContent represents the content of a message
type MessageContent struct {
	Text string `json:"text"` // Message text
}

// MessageOptions represents optional message settings
type MessageOptions struct {
	ScheduledTime *time.Time `json:"scheduled_time,omitempty"` // Time to send the message
	ExpiryTime    *time.Time `json:"expiry_time,omitempty"`    // Time after which the message should not be sent
	Priority      *string    `json:"priority,omitempty"`       // Message priority (high, normal, low)
	CallbackURL   *string    `json:"callback_url,omitempty"`   // URL for delivery status callbacks
	RequestDLR    *bool      `json:"request_dlr,omitempty"`    // Whether to request delivery reports
}

// MessageAttachment represents a media attachment for MMS
type MessageAttachment struct {
	Type        string `json:"type"`         // MIME type of the attachment
	URL         string `json:"url"`          // URL of the attachment
	Description string `json:"description"`  // Description of the attachment
}

// SendMessageResponse represents a response to a send message request
type SendMessageResponse struct {
	ID          string    `json:"id"`           // Unique message ID
	Status      string    `json:"status"`       // Current message status
	To          string    `json:"to"`           // Recipient phone number
	From        string    `json:"from"`         // Sender phone number or ID
	Channel     string    `json:"channel"`      // Message channel
	CreatedAt   time.Time `json:"created_at"`   // Time the message was created
	UpdatedAt   time.Time `json:"updated_at"`   // Time the message was last updated
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"` // Time the message is scheduled to be sent
}

// NumberLookupRequest represents a request to look up information about a phone number
type NumberLookupRequest struct {
	PhoneNumber string `json:"phone_number"` // Phone number to look up in E.164 format
}

// NumberLookupResponse represents a response to a number lookup request
type NumberLookupResponse struct {
	PhoneNumber      string  `json:"phone_number"`       // Phone number in E.164 format
	CountryCode      string  `json:"country_code"`       // ISO country code
	Valid            bool    `json:"valid"`             // Whether the number is valid
	Type             string  `json:"type"`              // Number type (mobile, landline, voip, etc.)
	Carrier          *string `json:"carrier,omitempty"` // Carrier name
	PortedCarrier    *string `json:"ported_carrier,omitempty"` // Ported carrier name
	PortedDate       *string `json:"ported_date,omitempty"`    // Date the number was ported
	Reachable        *bool   `json:"reachable,omitempty"`      // Whether the number is reachable
	RoamingInfo      *RoamingInfo `json:"roaming_info,omitempty"` // Roaming information
	CallerIDInfo     *CallerIDInfo `json:"caller_id_info,omitempty"` // Caller ID information
}

// RoamingInfo represents roaming information for a phone number
type RoamingInfo struct {
	Status      string  `json:"status"`       // Roaming status
	CountryCode *string `json:"country_code,omitempty"` // ISO country code where the number is roaming
	NetworkName *string `json:"network_name,omitempty"` // Network name where the number is roaming
}

// CallerIDInfo represents caller ID information for a phone number
type CallerIDInfo struct {
	Name        *string `json:"name,omitempty"`        // Caller name
	Type        *string `json:"type,omitempty"`        // Caller type
	Carrier     *string `json:"carrier,omitempty"`     // Caller carrier
	CountryCode *string `json:"country_code,omitempty"` // Caller country code
}

// BatchNumberLookupRequest represents a request to look up information about multiple phone numbers
type BatchNumberLookupRequest struct {
	PhoneNumbers []string `json:"phone_numbers"` // Phone numbers to look up in E.164 format
}

// BatchNumberLookupResponse represents a response to a batch number lookup request
type BatchNumberLookupResponse struct {
	Results []NumberLookupResponse `json:"results"` // Lookup results for each phone number
}

// MessageStatsRequest represents a request to get message statistics
type MessageStatsRequest struct {
	From      *time.Time `json:"from,omitempty"`      // Start date for filtering
	To        *time.Time `json:"to,omitempty"`        // End date for filtering
	Channel   *string    `json:"channel,omitempty"`   // Filter by channel
	Sender    *string    `json:"sender,omitempty"`    // Filter by sender
	Recipient *string    `json:"recipient,omitempty"` // Filter by recipient
}

// MessageStatsResponse represents a response to a message stats request
type MessageStatsResponse struct {
	TotalMessages   int                `json:"total_messages"`   // Total number of messages
	DeliveredCount  int                `json:"delivered_count"`  // Number of delivered messages
	FailedCount     int                `json:"failed_count"`     // Number of failed messages
	PendingCount    int                `json:"pending_count"`    // Number of pending messages
	ChannelBreakdown map[string]int    `json:"channel_breakdown"` // Breakdown by channel
	DailyStats      []DailyMessageStat `json:"daily_stats"`      // Daily statistics
}

// DailyMessageStat represents message statistics for a single day
type DailyMessageStat struct {
	Date            string `json:"date"`             // Date in YYYY-MM-DD format
	TotalMessages   int    `json:"total_messages"`   // Total number of messages
	DeliveredCount  int    `json:"delivered_count"`  // Number of delivered messages
	FailedCount     int    `json:"failed_count"`     // Number of failed messages
	PendingCount    int    `json:"pending_count"`    // Number of pending messages
}

// MessageAPIWebhookConfig represents configuration for webhooks in the Message API
type MessageAPIWebhookConfig struct {
	DeliveryStatusURL string `json:"delivery_status_url"` // URL for delivery status webhooks
	InboundMessageURL string `json:"inbound_message_url"` // URL for inbound message webhooks
	Enabled           bool   `json:"enabled"`            // Whether webhooks are enabled
	Secret            string `json:"secret"`             // Secret for webhook authentication
}

// SendingConfig represents configuration for message sending
type SendingConfig struct {
	DefaultSender    string `json:"default_sender"`     // Default sender ID
	FallbackSender   string `json:"fallback_sender"`    // Fallback sender ID
	MaxMessageLength int    `json:"max_message_length"` // Maximum message length
	AutoSplit        bool   `json:"auto_split"`         // Whether to automatically split long messages
	DLREnabled       bool   `json:"dlr_enabled"`        // Whether delivery reports are enabled
}

// OptOutConfig represents configuration for opt-out handling
type OptOutConfig struct {
	Enabled           bool     `json:"enabled"`             // Whether opt-out handling is enabled
	OptOutKeywords    []string `json:"opt_out_keywords"`    // Keywords that trigger opt-out
	OptInKeywords     []string `json:"opt_in_keywords"`     // Keywords that trigger opt-in
	OptOutMessage     string   `json:"opt_out_message"`     // Message sent when a user opts out
	OptInMessage      string   `json:"opt_in_message"`      // Message sent when a user opts in
	AutoResponseEnabled bool   `json:"auto_response_enabled"` // Whether to automatically respond to opt-out/opt-in
}
