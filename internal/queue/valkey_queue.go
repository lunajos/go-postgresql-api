package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/raging-racoons/api/internal/models"
)

const (
	// Queue names
	smsQueueKey          = "sms:queue"
	smsProcessingQueueKey = "sms:processing"
	smsFailedQueueKey    = "sms:failed"
	
	// Rate limiting keys
	smsRateLimitKey      = "sms:rate:limit"
	smsRateWindowKey     = "sms:rate:window"
	
	// Default settings
	defaultMaxSendRate   = 100 // messages per second
	defaultBurstSize     = 500
	defaultRetryDelay    = 60  // seconds
	defaultMaxRetries    = 3
)

// ValkeySMSQueue handles SMS message queuing and throttling using Valkey
type ValkeySMSQueue struct {
	client        *redis.Client
	logger        *log.Logger
	maxSendRate   int
	burstSize     int
	retryDelay    int
	maxRetries    int
}

// ValkeySMSQueueConfig holds configuration for the Valkey SMS queue
type ValkeySMSQueueConfig struct {
	MaxSendRate   int
	BurstSize     int
	RetryDelay    int
	MaxRetries    int
}

// NewValkeySMSQueue creates a new Valkey SMS queue
func NewValkeySMSQueue(client *redis.Client, logger *log.Logger, config *ValkeySMSQueueConfig) *ValkeySMSQueue {
	if config == nil {
		config = &ValkeySMSQueueConfig{
			MaxSendRate: defaultMaxSendRate,
			BurstSize:   defaultBurstSize,
			RetryDelay:  defaultRetryDelay,
			MaxRetries:  defaultMaxRetries,
		}
	}
	
	return &ValkeySMSQueue{
		client:        client,
		logger:        logger,
		maxSendRate:   config.MaxSendRate,
		burstSize:     config.BurstSize,
		retryDelay:    config.RetryDelay,
		maxRetries:    config.MaxRetries,
	}
}

// SMSQueueItem represents an item in the SMS queue
type SMSQueueItem struct {
	Message     *models.SMS `json:"message"`
	RetryCount  int         `json:"retry_count"`
	EnqueuedAt  time.Time   `json:"enqueued_at"`
	ProcessedAt *time.Time  `json:"processed_at,omitempty"`
	Priority    int         `json:"priority"` // Higher number = higher priority
}

// Enqueue adds a message to the queue with throttling
func (q *ValkeySMSQueue) Enqueue(ctx context.Context, message *models.SMS, priority int) error {
	// Create queue item
	item := &SMSQueueItem{
		Message:    message,
		RetryCount: 0,
		EnqueuedAt: time.Now(),
		Priority:   priority,
	}
	
	// Serialize the item
	itemBytes, err := json.Marshal(item)
	if err != nil {
		return fmt.Errorf("failed to marshal queue item: %w", err)
	}
	
	// Check if we can send immediately or need to queue
	allowed, err := q.checkRateLimit(ctx)
	if err != nil {
		return err
	}
	
	if allowed {
		// We can send immediately, add to processing queue
		err = q.client.LPush(ctx, smsProcessingQueueKey, itemBytes).Err()
		if err != nil {
			return fmt.Errorf("failed to add to processing queue: %w", err)
		}
		
		q.logger.Printf("Message %s added to processing queue", message.ID)
		return nil
	}
	
	// Add to the main queue based on priority
	// For high priority messages, use RPUSH to put at the front of the queue
	// For normal priority, use LPUSH to put at the end
	if priority > 0 {
		err = q.client.RPush(ctx, smsQueueKey, itemBytes).Err()
	} else {
		err = q.client.LPush(ctx, smsQueueKey, itemBytes).Err()
	}
	
	if err != nil {
		return fmt.Errorf("failed to add to queue: %w", err)
	}
	
	q.logger.Printf("Message %s added to queue with priority %d", message.ID, priority)
	return nil
}

// checkRateLimit checks if we can send a message based on the current rate limit
func (q *ValkeySMSQueue) checkRateLimit(ctx context.Context) (bool, error) {
	now := time.Now().UnixNano() / int64(time.Millisecond)
	windowKey := fmt.Sprintf("%s:%d", smsRateWindowKey, now/1000) // 1-second window
	
	// Use pipeline for efficiency
	pipe := q.client.Pipeline()
	
	// Increment the counter for this second
	incr := pipe.Incr(ctx, windowKey)
	
	// Set expiry on the window key (2 seconds to be safe)
	pipe.Expire(ctx, windowKey, 2*time.Second)
	
	// Get the current burst count
	burst := pipe.Get(ctx, smsRateLimitKey)
	
	// Execute the pipeline
	_, err := pipe.Exec(ctx)
	if err != nil && err != redis.Nil {
		return false, fmt.Errorf("failed to check rate limit: %w", err)
	}
	
	// Check if we're within the rate limit
	count := incr.Val()
	if count > int64(q.maxSendRate) {
		// We've exceeded the rate limit for this second
		// Check if we have burst capacity
		burstCount, _ := burst.Int64()
		if burstCount <= 0 {
			return false, nil
		}
		
		// Use burst capacity
		err = q.client.Decr(ctx, smsRateLimitKey).Err()
		if err != nil {
			return false, fmt.Errorf("failed to decrement burst count: %w", err)
		}
	}
	
	return true, nil
}

// RefillBurst refills the burst capacity periodically
func (q *ValkeySMSQueue) RefillBurst(ctx context.Context) {
	// Set initial burst capacity
	err := q.client.Set(ctx, smsRateLimitKey, q.burstSize, 0).Err()
	if err != nil {
		q.logger.Printf("Failed to set initial burst capacity: %v", err)
	}
	
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			// Refill burst capacity up to the maximum
			err := q.client.Set(ctx, smsRateLimitKey, q.burstSize, 0).Err()
			if err != nil {
				q.logger.Printf("Failed to refill burst capacity: %v", err)
			} else {
				q.logger.Printf("Burst capacity refilled to %d", q.burstSize)
			}
		case <-ctx.Done():
			return
		}
	}
}

// ProcessQueue processes messages from the queue
func (q *ValkeySMSQueue) ProcessQueue(ctx context.Context, processor func(context.Context, *models.SMS) error) {
	ticker := time.NewTicker(10 * time.Millisecond) // Check queue frequently
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			// Check if we can process more messages
			allowed, err := q.checkRateLimit(ctx)
			if err != nil {
				q.logger.Printf("Error checking rate limit: %v", err)
				continue
			}
			
			if !allowed {
				continue // Rate limit exceeded, try again later
			}
			
			// Move items from queue to processing
			q.moveQueueToProcessing(ctx)
			
			// Process items from processing queue
			q.processItems(ctx, processor)
			
		case <-ctx.Done():
			return
		}
	}
}

// moveQueueToProcessing moves items from the main queue to the processing queue
func (q *ValkeySMSQueue) moveQueueToProcessing(ctx context.Context) {
	// Use BRPOPLPUSH with a short timeout to move items atomically
	// This ensures items aren't lost if the process crashes
	result, err := q.client.BRPopLPush(ctx, smsQueueKey, smsProcessingQueueKey, 100*time.Millisecond).Result()
	if err != nil {
		if err != redis.Nil {
			q.logger.Printf("Error moving items to processing queue: %v", err)
		}
		return
	}
	
	if result != "" {
		q.logger.Printf("Moved item to processing queue")
	}
}

// processItems processes items from the processing queue
func (q *ValkeySMSQueue) processItems(ctx context.Context, processor func(context.Context, *models.SMS) error) {
	// Get an item from the processing queue
	result, err := q.client.LPop(ctx, smsProcessingQueueKey).Result()
	if err != nil {
		if err != redis.Nil {
			q.logger.Printf("Error getting item from processing queue: %v", err)
		}
		return
	}
	
	// Parse the item
	var item SMSQueueItem
	err = json.Unmarshal([]byte(result), &item)
	if err != nil {
		q.logger.Printf("Error parsing queue item: %v", err)
		return
	}
	
	// Process the message
	now := time.Now()
	item.ProcessedAt = &now
	
	err = processor(ctx, item.Message)
	if err != nil {
		q.logger.Printf("Error processing message %s: %v", item.Message.ID, err)
		
		// Increment retry count
		item.RetryCount++
		
		// Check if we should retry
		if item.RetryCount <= q.maxRetries {
			// Re-queue with a delay
			go func() {
				time.Sleep(time.Duration(q.retryDelay) * time.Second)
				
				// Serialize the item
				itemBytes, err := json.Marshal(item)
				if err != nil {
					q.logger.Printf("Failed to marshal queue item for retry: %v", err)
					return
				}
				
				// Add back to the queue
				err = q.client.LPush(ctx, smsQueueKey, itemBytes).Err()
				if err != nil {
					q.logger.Printf("Failed to re-queue item: %v", err)
				} else {
					q.logger.Printf("Message %s re-queued for retry %d/%d", 
						item.Message.ID, item.RetryCount, q.maxRetries)
				}
			}()
		} else {
			// Move to failed queue
			itemBytes, err := json.Marshal(item)
			if err != nil {
				q.logger.Printf("Failed to marshal queue item for failed queue: %v", err)
				return
			}
			
			err = q.client.LPush(ctx, smsFailedQueueKey, itemBytes).Err()
			if err != nil {
				q.logger.Printf("Failed to add to failed queue: %v", err)
			} else {
				q.logger.Printf("Message %s moved to failed queue after %d retries", 
					item.Message.ID, item.RetryCount)
			}
		}
	} else {
		q.logger.Printf("Successfully processed message %s", item.Message.ID)
	}
}

// GetQueueStats returns statistics about the queues
func (q *ValkeySMSQueue) GetQueueStats(ctx context.Context) (map[string]int64, error) {
	pipe := q.client.Pipeline()
	
	queueLen := pipe.LLen(ctx, smsQueueKey)
	processingLen := pipe.LLen(ctx, smsProcessingQueueKey)
	failedLen := pipe.LLen(ctx, smsFailedQueueKey)
	burstRemaining := pipe.Get(ctx, smsRateLimitKey)
	
	_, err := pipe.Exec(ctx)
	if err != nil && err != redis.Nil {
		return nil, fmt.Errorf("failed to get queue stats: %w", err)
	}
	
	burst, _ := burstRemaining.Int64()
	
	return map[string]int64{
		"queued":     queueLen.Val(),
		"processing": processingLen.Val(),
		"failed":     failedLen.Val(),
		"burst":      burst,
	}, nil
}

// UpdateSendRate updates the maximum send rate
func (q *ValkeySMSQueue) UpdateSendRate(ctx context.Context, newRate int) error {
	q.maxSendRate = newRate
	q.logger.Printf("Send rate updated to %d messages per second", newRate)
	return nil
}

// PurgeQueues purges all queues (for testing/admin purposes)
func (q *ValkeySMSQueue) PurgeQueues(ctx context.Context) error {
	pipe := q.client.Pipeline()
	
	pipe.Del(ctx, smsQueueKey)
	pipe.Del(ctx, smsProcessingQueueKey)
	pipe.Del(ctx, smsFailedQueueKey)
	
	_, err := pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("failed to purge queues: %w", err)
	}
	
	q.logger.Printf("All SMS queues purged")
	return nil
}
