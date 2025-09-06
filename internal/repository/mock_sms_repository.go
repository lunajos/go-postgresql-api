package repository

import (
	"context"
	"sync"
	"time"

	"github.com/raging-racoons/api/internal/models"
)

// MockSMSRepository is a mock implementation of the SMS repository for testing
type MockSMSRepository struct {
	messages         map[string]*models.SMS
	deliveryReports  map[string]*models.DeliveryStatusWebhookPayload
	inboundMessages  map[string]*models.InboundSMSWebhookPayload
	webhookConfigs   map[uint]*models.WebhookConfig
	deliveryAttempts map[uint]*models.WebhookDeliveryAttempt
	mu               sync.RWMutex
	nextID           uint
}

// NewMockSMSRepository creates a new mock SMS repository
func NewMockSMSRepository() *MockSMSRepository {
	return &MockSMSRepository{
		messages:         make(map[string]*models.SMS),
		deliveryReports:  make(map[string]*models.DeliveryStatusWebhookPayload),
		inboundMessages:  make(map[string]*models.InboundSMSWebhookPayload),
		webhookConfigs:   make(map[uint]*models.WebhookConfig),
		deliveryAttempts: make(map[uint]*models.WebhookDeliveryAttempt),
		nextID:           1,
	}
}

// CreateSMSMessage stores a new SMS message
func (r *MockSMSRepository) CreateSMSMessage(ctx context.Context, message *models.SMS) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.messages[message.ID] = message
	return nil
}

// UpdateSMSStatus updates the status of an SMS message
func (r *MockSMSRepository) UpdateSMSStatus(ctx context.Context, externalID string, status string, errorMessage *string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if message, ok := r.messages[externalID]; ok {
		message.Status = status
		message.ErrorMessage = errorMessage
		message.UpdatedAt = time.Now()

		if status == models.SMSStatusDelivered {
			now := time.Now()
			message.DeliveredAt = &now
		} else if status == models.SMSStatusFailed {
			now := time.Now()
			message.FailedAt = &now
		}
	}

	return nil
}

// CreateDeliveryReport stores a delivery report
func (r *MockSMSRepository) CreateDeliveryReport(ctx context.Context, externalID string, status string, errorCode, errorMessage *string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	report := &models.DeliveryStatusWebhookPayload{
		ID:          externalID,
		Status:      status,
		Timestamp:   time.Now(),
		ErrorCode:   errorCode,
		ErrorMessage: errorMessage,
	}

	r.deliveryReports[externalID] = report

	// Also update the SMS message status
	return r.UpdateSMSStatus(ctx, externalID, status, errorMessage)
}

// CreateInboundMessage stores an inbound SMS message
func (r *MockSMSRepository) CreateInboundMessage(ctx context.Context, message *models.InboundSMSWebhookPayload) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.inboundMessages[message.ID] = message
	return nil
}

// GetSMSByExternalID retrieves an SMS message by its external ID
func (r *MockSMSRepository) GetSMSByExternalID(ctx context.Context, externalID string) (*models.SMS, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if message, ok := r.messages[externalID]; ok {
		return message, nil
	}

	return nil, nil
}

// GetSMSHistory retrieves SMS message history with pagination and filtering
func (r *MockSMSRepository) GetSMSHistory(ctx context.Context, req *models.SMSHistoryRequest) (*models.SMSHistoryResponse, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var messages []models.SMSStatusResponse
	for _, sms := range r.messages {
		// Apply filters
		if req.Status != nil && sms.Status != *req.Status {
			continue
		}

		if req.Sender != nil && sms.From != *req.Sender {
			continue
		}

		if req.Recipient != nil && sms.To != *req.Recipient {
			continue
		}

		if req.From != nil && sms.CreatedAt.Before(*req.From) {
			continue
		}

		if req.To != nil && sms.CreatedAt.After(*req.To) {
			continue
		}

		messages = append(messages, models.SMSStatusResponse{
			ID:           sms.ID,
			Status:       sms.Status,
			To:           sms.To,
			From:         sms.From,
			CreatedAt:    sms.CreatedAt,
			UpdatedAt:    sms.UpdatedAt,
			DeliveredAt:  sms.DeliveredAt,
			FailedAt:     sms.FailedAt,
			ErrorMessage: sms.ErrorMessage,
		})
	}

	// Simple pagination
	start := (req.Page - 1) * req.PageSize
	end := start + req.PageSize
	if start >= len(messages) {
		start = 0
		end = 0
	}
	if end > len(messages) {
		end = len(messages)
	}

	pagedMessages := messages
	if start < end {
		pagedMessages = messages[start:end]
	} else {
		pagedMessages = []models.SMSStatusResponse{}
	}

	return &models.SMSHistoryResponse{
		Messages:   pagedMessages,
		TotalCount: len(messages),
		Page:       req.Page,
		PageSize:   req.PageSize,
		TotalPages: (len(messages) + req.PageSize - 1) / req.PageSize,
	}, nil
}

// CreateWebhookConfig creates a new webhook configuration
func (r *MockSMSRepository) CreateWebhookConfig(ctx context.Context, userID uint, name, eventType, url, secret string) (*models.WebhookConfig, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	id := r.nextID
	r.nextID++

	webhook := &models.WebhookConfig{
		ID:        id,
		UserID:    userID,
		Name:      name,
		EventType: eventType,
		URL:       url,
		Secret:    secret,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	r.webhookConfigs[id] = webhook
	return webhook, nil
}

// GetWebhookConfigsByEventType retrieves webhook configurations by event type
func (r *MockSMSRepository) GetWebhookConfigsByEventType(ctx context.Context, eventType string) ([]models.WebhookConfig, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var webhooks []models.WebhookConfig
	for _, webhook := range r.webhookConfigs {
		if webhook.EventType == eventType && webhook.IsActive {
			webhooks = append(webhooks, *webhook)
		}
	}

	return webhooks, nil
}

// CreateWebhookDeliveryAttempt creates a new webhook delivery attempt
func (r *MockSMSRepository) CreateWebhookDeliveryAttempt(ctx context.Context, webhookID uint, payload interface{}, smsID, deliveryReportID, inboundMessageID *uint) (*models.WebhookDeliveryAttempt, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	id := r.nextID
	r.nextID++

	attempt := &models.WebhookDeliveryAttempt{
		ID:               id,
		WebhookID:        webhookID,
		SMSID:            smsID,
		DeliveryReportID: deliveryReportID,
		InboundMessageID: inboundMessageID,
		Status:           "pending",
		AttemptCount:     0,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	r.deliveryAttempts[id] = attempt
	return attempt, nil
}

// UpdateWebhookDeliveryAttempt updates a webhook delivery attempt
func (r *MockSMSRepository) UpdateWebhookDeliveryAttempt(ctx context.Context, id uint, status string, statusCode *int, responseBody, errorMessage *string, nextAttemptAt *time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if attempt, ok := r.deliveryAttempts[id]; ok {
		attempt.Status = status
		attempt.StatusCode = statusCode
		attempt.ResponseBody = responseBody
		attempt.ErrorMessage = errorMessage
		attempt.NextAttemptAt = nextAttemptAt
		attempt.AttemptCount++
		attempt.UpdatedAt = time.Now()
	}

	return nil
}

// GetPendingWebhookDeliveryAttempts retrieves pending webhook delivery attempts
func (r *MockSMSRepository) GetPendingWebhookDeliveryAttempts(ctx context.Context, limit int) ([]models.WebhookDeliveryAttempt, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var attempts []models.WebhookDeliveryAttempt
	for _, attempt := range r.deliveryAttempts {
		if attempt.Status == "pending" && (attempt.NextAttemptAt == nil || attempt.NextAttemptAt.Before(time.Now())) {
			attempts = append(attempts, *attempt)
			if len(attempts) >= limit {
				break
			}
		}
	}

	return attempts, nil
}
