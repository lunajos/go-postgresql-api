package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/raging-racoons/api/internal/models"
	"gorm.io/gorm"
)

// GormSMSRepository handles database operations for SMS messages using GORM
type GormSMSRepository struct {
	db *gorm.DB
}

// NewGormSMSRepository creates a new SMS repository using GORM
func NewGormSMSRepository(db *gorm.DB) *GormSMSRepository {
	return &GormSMSRepository{
		db: db,
	}
}

// CreateSMSMessage stores a new SMS message in the database
func (r *GormSMSRepository) CreateSMSMessage(ctx context.Context, message *models.SMS) error {
	// Convert to GORM model
	sms := models.GormSMS{
		ExternalID:   message.ID,
		ToNumber:     message.To,
		FromNumber:   message.From,
		MessageBody:  message.Message,
		Provider:     "sinch",
		Status:       message.Status,
		SentAt:       &time.Time{},
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if message.ErrorMessage != nil {
		sms.ErrorMessage = message.ErrorMessage
	}

	if message.BulkID != nil {
		sms.BulkID = message.BulkID
	}

	// Use context with GORM
	result := r.db.WithContext(ctx).Create(&sms)
	if result.Error != nil {
		return fmt.Errorf("failed to create SMS message: %w", result.Error)
	}

	return nil
}

// UpdateSMSStatus updates the status of an SMS message
func (r *GormSMSRepository) UpdateSMSStatus(ctx context.Context, externalID string, status string, errorMessage *string) error {
	// Use context with GORM
	result := r.db.WithContext(ctx).Model(&models.GormSMS{}).
		Where("external_id = ?", externalID).
		Updates(map[string]interface{}{
			"status":        status,
			"error_message": errorMessage,
			"updated_at":    time.Now(),
		})

	if result.Error != nil {
		return fmt.Errorf("failed to update SMS status: %w", result.Error)
	}

	// Update delivered_at or failed_at based on status
	if status == models.SMSStatusDelivered {
		now := time.Now()
		r.db.WithContext(ctx).Model(&models.GormSMS{}).
			Where("external_id = ?", externalID).
			Update("delivered_at", now)
	} else if status == models.SMSStatusFailed {
		now := time.Now()
		r.db.WithContext(ctx).Model(&models.GormSMS{}).
			Where("external_id = ?", externalID).
			Update("failed_at", now)
	}

	return nil
}

// CreateDeliveryReport stores a delivery report in the database
func (r *GormSMSRepository) CreateDeliveryReport(ctx context.Context, externalID string, status string, errorCode, errorMessage *string) error {
	// First, find the SMS message ID
	var sms models.GormSMS
	result := r.db.WithContext(ctx).Where("external_id = ?", externalID).First(&sms)
	if result.Error != nil {
		return fmt.Errorf("failed to find SMS message: %w", result.Error)
	}

	// Create the delivery report
	report := models.GormDeliveryReport{
		SMSID:        sms.ID,
		ExternalID:   externalID,
		Status:       status,
		ErrorCode:    errorCode,
		ErrorMessage: errorMessage,
		ReceivedAt:   time.Now(),
	}

	result = r.db.WithContext(ctx).Create(&report)
	if result.Error != nil {
		return fmt.Errorf("failed to create delivery report: %w", result.Error)
	}

	// Also update the SMS message status
	return r.UpdateSMSStatus(ctx, externalID, status, errorMessage)
}

// CreateInboundMessage stores an inbound SMS message in the database
func (r *GormSMSRepository) CreateInboundMessage(ctx context.Context, message *models.InboundSMSWebhookPayload) error {
	// Convert to GORM model
	inbound := models.GormInboundMessage{
		ExternalID:  message.ID,
		FromNumber:  message.From,
		ToNumber:    message.To,
		MessageBody: message.Message,
		Provider:    "sinch",
		ReceivedAt:  message.Timestamp,
	}

	// Use context with GORM
	result := r.db.WithContext(ctx).Create(&inbound)
	if result.Error != nil {
		return fmt.Errorf("failed to create inbound message: %w", result.Error)
	}

	return nil
}

// GetSMSByExternalID retrieves an SMS message by its external ID
func (r *GormSMSRepository) GetSMSByExternalID(ctx context.Context, externalID string) (*models.SMS, error) {
	var gormSMS models.GormSMS
	result := r.db.WithContext(ctx).Where("external_id = ?", externalID).First(&gormSMS)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get SMS message: %w", result.Error)
	}

	// Convert to models.SMS
	sms := &models.SMS{
		ID:          gormSMS.ExternalID,
		To:          gormSMS.ToNumber,
		From:        gormSMS.FromNumber,
		Message:     gormSMS.MessageBody,
		Status:      gormSMS.Status,
		CreatedAt:   gormSMS.CreatedAt,
		UpdatedAt:   gormSMS.UpdatedAt,
		DeliveredAt: gormSMS.DeliveredAt,
		FailedAt:    gormSMS.FailedAt,
		ErrorMessage: gormSMS.ErrorMessage,
	}

	if gormSMS.BulkID != nil {
		sms.BulkID = gormSMS.BulkID
	}

	return sms, nil
}

// GetSMSHistory retrieves SMS message history with pagination and filtering
func (r *GormSMSRepository) GetSMSHistory(ctx context.Context, req *models.SMSHistoryRequest) (*models.SMSHistoryResponse, error) {
	var gormSMSList []models.GormSMS
	var totalCount int64

	// Build the query with filters
	query := r.db.WithContext(ctx).Model(&models.GormSMS{})

	// Add filters
	if req.From != nil {
		query = query.Where("created_at >= ?", req.From)
	}

	if req.To != nil {
		query = query.Where("created_at <= ?", req.To)
	}

	if req.Status != nil {
		query = query.Where("status = ?", *req.Status)
	}

	if req.Sender != nil {
		query = query.Where("from_number = ?", *req.Sender)
	}

	if req.Recipient != nil {
		query = query.Where("to_number = ?", *req.Recipient)
	}

	// Get total count
	query.Count(&totalCount)

	// Get paginated results
	result := query.Order("created_at DESC").
		Limit(req.PageSize).
		Offset((req.Page - 1) * req.PageSize).
		Find(&gormSMSList)

	if result.Error != nil {
		return nil, fmt.Errorf("failed to get SMS history: %w", result.Error)
	}

	// Convert to models.SMSStatusResponse
	var messages []models.SMSStatusResponse
	for _, gormSMS := range gormSMSList {
		messages = append(messages, models.SMSStatusResponse{
			ID:           gormSMS.ExternalID,
			Status:       gormSMS.Status,
			To:           gormSMS.ToNumber,
			From:         gormSMS.FromNumber,
			CreatedAt:    gormSMS.CreatedAt,
			UpdatedAt:    gormSMS.UpdatedAt,
			DeliveredAt:  gormSMS.DeliveredAt,
			FailedAt:     gormSMS.FailedAt,
			ErrorMessage: gormSMS.ErrorMessage,
		})
	}

	// Calculate total pages
	totalPages := int(totalCount) / req.PageSize
	if int(totalCount)%req.PageSize > 0 {
		totalPages++
	}

	return &models.SMSHistoryResponse{
		Messages:   messages,
		TotalCount: int(totalCount),
		Page:       req.Page,
		PageSize:   req.PageSize,
		TotalPages: totalPages,
	}, nil
}

// CreateWebhookConfig creates a new webhook configuration
func (r *GormSMSRepository) CreateWebhookConfig(ctx context.Context, userID uint, name, eventType, url, secret string) (*models.WebhookConfig, error) {
	// Create GORM model
	gormWebhook := models.GormWebhookConfig{
		UserID:    userID,
		Name:      name,
		EventType: eventType,
		URL:       url,
		Secret:    secret,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	result := r.db.WithContext(ctx).Create(&gormWebhook)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to create webhook configuration: %w", result.Error)
	}

	// Convert to API model
	webhook := &models.WebhookConfig{
		ID:        gormWebhook.ID,
		UserID:    gormWebhook.UserID,
		Name:      gormWebhook.Name,
		EventType: gormWebhook.EventType,
		URL:       gormWebhook.URL,
		Secret:    gormWebhook.Secret,
		IsActive:  gormWebhook.IsActive,
		CreatedAt: gormWebhook.CreatedAt,
		UpdatedAt: gormWebhook.UpdatedAt,
	}

	return webhook, nil
}

// GetWebhookConfigsByEventType retrieves webhook configurations by event type
func (r *GormSMSRepository) GetWebhookConfigsByEventType(ctx context.Context, eventType string) ([]models.WebhookConfig, error) {
	var gormWebhooks []models.GormWebhookConfig
	result := r.db.WithContext(ctx).Where("event_type = ? AND is_active = ?", eventType, true).Find(&gormWebhooks)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to get webhook configurations: %w", result.Error)
	}

	// Convert to API models
	webhooks := make([]models.WebhookConfig, len(gormWebhooks))
	for i, gw := range gormWebhooks {
		webhooks[i] = models.WebhookConfig{
			ID:        gw.ID,
			UserID:    gw.UserID,
			Name:      gw.Name,
			EventType: gw.EventType,
			URL:       gw.URL,
			Secret:    gw.Secret,
			IsActive:  gw.IsActive,
			CreatedAt: gw.CreatedAt,
			UpdatedAt: gw.UpdatedAt,
		}
	}

	return webhooks, nil
}

// CreateWebhookDeliveryAttempt creates a new webhook delivery attempt
func (r *GormSMSRepository) CreateWebhookDeliveryAttempt(ctx context.Context, webhookID uint, payload interface{}, smsID, deliveryReportID, inboundMessageID *uint) (*models.WebhookDeliveryAttempt, error) {
	// Convert payload to JSON
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	attempt := models.WebhookDeliveryAttempt{
		WebhookID:        webhookID,
		SMSID:            smsID,
		DeliveryReportID: deliveryReportID,
		InboundMessageID: inboundMessageID,
		Payload:          payloadBytes,
		Status:           "pending",
		AttemptCount:     0,
		NextAttemptAt:    nil,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	result := r.db.WithContext(ctx).Create(&attempt)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to create webhook delivery attempt: %w", result.Error)
	}

	return &attempt, nil
}

// UpdateWebhookDeliveryAttempt updates a webhook delivery attempt
func (r *GormSMSRepository) UpdateWebhookDeliveryAttempt(ctx context.Context, id uint, status string, statusCode *int, responseBody, errorMessage *string, nextAttemptAt *time.Time) error {
	updates := map[string]interface{}{
		"status":        status,
		"status_code":   statusCode,
		"response_body": responseBody,
		"error_message": errorMessage,
		"attempt_count": gorm.Expr("attempt_count + 1"),
		"next_attempt_at": nextAttemptAt,
		"updated_at":    time.Now(),
	}

	result := r.db.WithContext(ctx).Model(&models.WebhookDeliveryAttempt{}).Where("id = ?", id).Updates(updates)
	if result.Error != nil {
		return fmt.Errorf("failed to update webhook delivery attempt: %w", result.Error)
	}

	return nil
}

// GetPendingWebhookDeliveryAttempts retrieves pending webhook delivery attempts
func (r *GormSMSRepository) GetPendingWebhookDeliveryAttempts(ctx context.Context, limit int) ([]models.WebhookDeliveryAttempt, error) {
	var attempts []models.WebhookDeliveryAttempt
	result := r.db.WithContext(ctx).
		Preload("Webhook").
		Where("status = ? AND (next_attempt_at IS NULL OR next_attempt_at <= ?)", "pending", time.Now()).
		Order("created_at ASC").
		Limit(limit).
		Find(&attempts)

	if result.Error != nil {
		return nil, fmt.Errorf("failed to get pending webhook delivery attempts: %w", result.Error)
	}

	return attempts, nil
}
