package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/raging-racoons/api/internal/models"
	"github.com/raging-racoons/api/internal/repository"
)

// RetrySchedule defines the retry schedule for webhook delivery attempts
var RetrySchedule = []time.Duration{
	30 * time.Second,  // First retry after 30 seconds
	2 * time.Minute,   // Second retry after 2 minutes
	10 * time.Minute,  // Third retry after 10 minutes
	30 * time.Minute,  // Fourth retry after 30 minutes
	2 * time.Hour,     // Fifth retry after 2 hours
	6 * time.Hour,     // Sixth retry after 6 hours
	24 * time.Hour,    // Seventh retry after 24 hours
}

// WebhookProcessor handles webhook delivery with retry logic
type WebhookProcessor struct {
	repo      *repository.GormSMSRepository
	logger    *log.Logger
	client    *http.Client
	maxRetries int
}

// NewWebhookProcessor creates a new webhook processor
func NewWebhookProcessor(repo *repository.GormSMSRepository, logger *log.Logger) *WebhookProcessor {
	return &WebhookProcessor{
		repo:      repo,
		logger:    logger,
		client:    &http.Client{
			Timeout: 10 * time.Second,
		},
		maxRetries: len(RetrySchedule),
	}
}

// ProcessPendingWebhooks processes pending webhook delivery attempts
func (p *WebhookProcessor) ProcessPendingWebhooks(ctx context.Context) error {
	// Get pending webhook delivery attempts
	attempts, err := p.repo.GetPendingWebhookDeliveryAttempts(ctx, 100)
	if err != nil {
		return fmt.Errorf("failed to get pending webhook delivery attempts: %w", err)
	}

	if len(attempts) == 0 {
		return nil
	}

	p.logger.Printf("Processing %d pending webhook delivery attempts", len(attempts))

	// Process each attempt
	for _, attempt := range attempts {
		err := p.processWebhookDeliveryAttempt(ctx, &attempt)
		if err != nil {
			p.logger.Printf("Error processing webhook delivery attempt %d: %v", attempt.ID, err)
		}
	}

	return nil
}

// processWebhookDeliveryAttempt processes a single webhook delivery attempt
func (p *WebhookProcessor) processWebhookDeliveryAttempt(ctx context.Context, attempt *models.WebhookDeliveryAttempt) error {
	// Get the webhook configuration
	webhook := attempt.Webhook
	if webhook.ID == 0 {
		return fmt.Errorf("webhook configuration not found")
	}

	// Parse the payload
	var payload map[string]interface{}
	err := json.Unmarshal(attempt.Payload, &payload)
	if err != nil {
		return fmt.Errorf("failed to parse payload: %w", err)
	}

	// Add timestamp to payload
	payload["timestamp"] = time.Now().UTC().Format(time.RFC3339)
	payload["attempt_count"] = attempt.AttemptCount + 1

	// Serialize the payload
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	// Create the request
	req, err := http.NewRequestWithContext(ctx, "POST", webhook.URL, bytes.NewBuffer(payloadBytes))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "RagingRacoons-SMS-Webhook/1.0")
	req.Header.Set("X-Webhook-ID", fmt.Sprintf("%d", webhook.ID))
	req.Header.Set("X-Attempt-Count", fmt.Sprintf("%d", attempt.AttemptCount+1))

	// Add signature if secret is provided
	if webhook.Secret != "" {
		signature := p.generateSignature(payloadBytes, webhook.Secret)
		req.Header.Set("X-Webhook-Signature", signature)
	}

	// Send the request
	resp, err := p.client.Do(req)
	
	// Update the attempt
	var statusCode *int
	var responseBody *string
	var errorMsg *string
	var nextAttemptAt *time.Time
	
	if err != nil {
		// Request failed
		errStr := err.Error()
		errorMsg = &errStr
		
		// Schedule retry if we haven't exceeded max retries
		if attempt.AttemptCount < p.maxRetries {
			next := time.Now().Add(RetrySchedule[attempt.AttemptCount])
			nextAttemptAt = &next
		}
		
		err = p.repo.UpdateWebhookDeliveryAttempt(ctx, attempt.ID, "failed", statusCode, responseBody, errorMsg, nextAttemptAt)
		if err != nil {
			return fmt.Errorf("failed to update webhook delivery attempt: %w", err)
		}
		
		return fmt.Errorf("webhook delivery failed: %w", err)
	}
	
	defer resp.Body.Close()
	
	// Read response body
	var buf bytes.Buffer
	_, err = buf.ReadFrom(resp.Body)
	if err != nil {
		respStr := "failed to read response body"
		responseBody = &respStr
	} else {
		respStr := buf.String()
		responseBody = &respStr
	}
	
	// Get status code
	sc := resp.StatusCode
	statusCode = &sc
	
	// Check if successful
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		// Success
		err = p.repo.UpdateWebhookDeliveryAttempt(ctx, attempt.ID, "success", statusCode, responseBody, nil, nil)
		if err != nil {
			return fmt.Errorf("failed to update webhook delivery attempt: %w", err)
		}
		
		p.logger.Printf("Webhook delivery successful for attempt %d", attempt.ID)
		return nil
	}
	
	// Failed with HTTP error
	errStr := fmt.Sprintf("HTTP error: %d", resp.StatusCode)
	errorMsg = &errStr
	
	// Schedule retry if we haven't exceeded max retries
	if attempt.AttemptCount < p.maxRetries {
		next := time.Now().Add(RetrySchedule[attempt.AttemptCount])
		nextAttemptAt = &next
	}
	
	err = p.repo.UpdateWebhookDeliveryAttempt(ctx, attempt.ID, "failed", statusCode, responseBody, errorMsg, nextAttemptAt)
	if err != nil {
		return fmt.Errorf("failed to update webhook delivery attempt: %w", err)
	}
	
	return fmt.Errorf("webhook delivery failed with status code %d", resp.StatusCode)
}

// generateSignature generates a signature for the payload
func (p *WebhookProcessor) generateSignature(payload []byte, secret string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write(payload)
	return hex.EncodeToString(h.Sum(nil))
}

// QueueWebhook queues a webhook for delivery
func (p *WebhookProcessor) QueueWebhook(ctx context.Context, eventType string, payload interface{}, smsID, deliveryReportID, inboundMessageID *uint) error {
	// Get webhook configurations for this event type
	webhooks, err := p.repo.GetWebhookConfigsByEventType(ctx, eventType)
	if err != nil {
		return fmt.Errorf("failed to get webhook configurations: %w", err)
	}
	
	if len(webhooks) == 0 {
		p.logger.Printf("No webhook configurations found for event type %s", eventType)
		return nil
	}
	
	// Queue a delivery attempt for each webhook
	for _, webhook := range webhooks {
		_, err := p.repo.CreateWebhookDeliveryAttempt(ctx, webhook.ID, payload, smsID, deliveryReportID, inboundMessageID)
		if err != nil {
			p.logger.Printf("Failed to create webhook delivery attempt for webhook %d: %v", webhook.ID, err)
			continue
		}
		
		p.logger.Printf("Queued webhook delivery for webhook %d, event type %s", webhook.ID, eventType)
	}
	
	return nil
}

// StartProcessor starts the webhook processor
func (p *WebhookProcessor) StartProcessor(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			err := p.ProcessPendingWebhooks(ctx)
			if err != nil {
				p.logger.Printf("Error processing pending webhooks: %v", err)
			}
		case <-ctx.Done():
			return
		}
	}
}
