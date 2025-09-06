package webhook

import (
	"context"
	"log"
	"sync"
)

// MockWebhookProcessor is a mock implementation of the webhook processor for testing
type MockWebhookProcessor struct {
	logger        *log.Logger
	webhooks      map[string]interface{}
	mu            sync.RWMutex
}

// NewMockWebhookProcessor creates a new mock webhook processor
func NewMockWebhookProcessor(logger *log.Logger) *MockWebhookProcessor {
	return &MockWebhookProcessor{
		logger:   logger,
		webhooks: make(map[string]interface{}),
	}
}

// ProcessPendingWebhooks processes pending webhook delivery attempts
func (p *MockWebhookProcessor) ProcessPendingWebhooks(ctx context.Context) error {
	p.logger.Println("Mock webhook processor: processing pending webhooks")
	return nil
}

// QueueWebhook queues a webhook for delivery
func (p *MockWebhookProcessor) QueueWebhook(ctx context.Context, eventType string, payload interface{}, smsID, deliveryReportID, inboundMessageID *uint) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	key := eventType
	if smsID != nil {
		key += "-sms-" + string(*smsID)
	}
	if deliveryReportID != nil {
		key += "-dr-" + string(*deliveryReportID)
	}
	if inboundMessageID != nil {
		key += "-in-" + string(*inboundMessageID)
	}

	p.webhooks[key] = payload
	p.logger.Printf("Mock webhook processor: queued webhook for event type %s", eventType)
	return nil
}

// StartProcessor starts the webhook processor
func (p *MockWebhookProcessor) StartProcessor(ctx context.Context) {
	p.logger.Println("Mock webhook processor started")
	
	// Just wait for context cancellation
	<-ctx.Done()
	p.logger.Println("Mock webhook processor stopped")
}
