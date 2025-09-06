package models

import (
	"time"
)

// GormSMS represents an SMS message in the database using GORM
type GormSMS struct {
	ID           uint           `gorm:"primaryKey"`
	ExternalID   string         `gorm:"column:external_id;index:idx_external_id,unique"`
	UserID       *uint          `gorm:"column:user_id"`
	ToNumber     string         `gorm:"column:to_number;index:idx_to_number"`
	FromNumber   string         `gorm:"column:from_number;index:idx_from_number"`
	MessageBody  string         `gorm:"column:message_body"`
	Provider     string         `gorm:"column:provider"`
	Status       string         `gorm:"column:status;index:idx_status"`
	ErrorMessage *string        `gorm:"column:error_message"`
	SentAt       *time.Time     `gorm:"column:sent_at"`
	DeliveredAt  *time.Time     `gorm:"column:delivered_at"`
	FailedAt     *time.Time     `gorm:"column:failed_at"`
	BulkID       *string        `gorm:"column:bulk_id"`
	WebhookID    *uint          `gorm:"column:webhook_id"`
	Webhook      *WebhookConfig `gorm:"foreignKey:WebhookID"`
	CreatedAt    time.Time      `gorm:"column:created_at"`
	UpdatedAt    time.Time      `gorm:"column:updated_at"`
}

// TableName specifies the table name for GormSMS
func (GormSMS) TableName() string {
	return "sms_messages"
}

// GormDeliveryReport represents an SMS delivery report in the database using GORM
type GormDeliveryReport struct {
	ID           uint      `gorm:"primaryKey"`
	SMSID        uint      `gorm:"column:sms_id;index:idx_sms_id"`
	SMS          GormSMS   `gorm:"foreignKey:SMSID"`
	ExternalID   string    `gorm:"column:external_id"`
	Status       string    `gorm:"column:status"`
	ErrorCode    *string   `gorm:"column:error_code"`
	ErrorMessage *string   `gorm:"column:error_message"`
	ReceivedAt   time.Time `gorm:"column:received_at"`
}

// TableName specifies the table name for GormDeliveryReport
func (GormDeliveryReport) TableName() string {
	return "sms_delivery_reports"
}

// GormInboundMessage represents an inbound SMS message in the database using GORM
type GormInboundMessage struct {
	ID          uint      `gorm:"primaryKey"`
	ExternalID  string    `gorm:"column:external_id"`
	FromNumber  string    `gorm:"column:from_number;index:idx_from_number"`
	ToNumber    string    `gorm:"column:to_number"`
	MessageBody string    `gorm:"column:message_body"`
	Provider    string    `gorm:"column:provider"`
	ReceivedAt  time.Time `gorm:"column:received_at;index:idx_received_at"`
}

// TableName specifies the table name for GormInboundMessage
func (GormInboundMessage) TableName() string {
	return "sms_inbound_messages"
}

// GormWebhookConfig represents a webhook configuration in the database using GORM
type GormWebhookConfig struct {
	ID        uint      `gorm:"primaryKey"`
	UserID    uint      `gorm:"column:user_id;index:idx_user_id"`
	Name      string    `gorm:"column:name"`
	EventType string    `gorm:"column:event_type;index:idx_event_type"`
	URL       string    `gorm:"column:url"`
	Secret    string    `gorm:"column:secret"`
	IsActive  bool      `gorm:"column:is_active"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

// TableName specifies the table name for GormWebhookConfig
func (GormWebhookConfig) TableName() string {
	return "webhook_configurations"
}

// WebhookDeliveryAttempt represents a webhook delivery attempt in the database using GORM
type WebhookDeliveryAttempt struct {
	ID               uint           `gorm:"primaryKey"`
	WebhookID        uint           `gorm:"column:webhook_id;index:idx_webhook_id"`
	Webhook          GormWebhookConfig  `gorm:"foreignKey:WebhookID"`
	SMSID            *uint          `gorm:"column:sms_id"`
	SMS              *GormSMS       `gorm:"foreignKey:SMSID"`
	DeliveryReportID *uint          `gorm:"column:delivery_report_id"`
	DeliveryReport   *GormDeliveryReport `gorm:"foreignKey:DeliveryReportID"`
	InboundMessageID *uint          `gorm:"column:inbound_message_id"`
	InboundMessage   *GormInboundMessage `gorm:"foreignKey:InboundMessageID"`
	Payload          []byte         `gorm:"column:payload;type:jsonb"`
	Status           string         `gorm:"column:status;index:idx_status"`
	StatusCode       *int           `gorm:"column:status_code"`
	ResponseBody     *string        `gorm:"column:response_body"`
	ErrorMessage     *string        `gorm:"column:error_message"`
	AttemptCount     int            `gorm:"column:attempt_count"`
	NextAttemptAt    *time.Time     `gorm:"column:next_attempt_at;index:idx_next_attempt_at"`
	CreatedAt        time.Time      `gorm:"column:created_at"`
	UpdatedAt        time.Time      `gorm:"column:updated_at"`
}

// TableName specifies the table name for WebhookDeliveryAttempt
func (WebhookDeliveryAttempt) TableName() string {
	return "webhook_delivery_attempts"
}
