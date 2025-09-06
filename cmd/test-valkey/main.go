package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/raging-racoons/api/internal/config"
	"github.com/raging-racoons/api/internal/models"
	"github.com/raging-racoons/api/internal/queue"
)

func main() {
	// Create logger
	logger := log.New(os.Stdout, "[Valkey Test] ", log.LstdFlags)

	// Create context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Load Valkey configuration
	logger.Println("Loading Valkey configuration...")
	valkeyConfig, err := config.LoadValkeyConfig()
	if err != nil {
		logger.Fatalf("Failed to load Valkey configuration: %v", err)
	}

	// Override with environment variables
	valkeyConfig.Host = getEnv("VALKEY_HOST", valkeyConfig.Host)
	valkeyConfig.Port = getEnv("VALKEY_PORT", valkeyConfig.Port)
	valkeyConfig.Password = getEnv("VALKEY_PASSWORD", valkeyConfig.Password)
	valkeyConfig.DB = getEnvAsInt("VALKEY_DB", valkeyConfig.DB)

	// Create Valkey client
	logger.Printf("Connecting to Valkey at %s:%s...", valkeyConfig.Host, valkeyConfig.Port)
	valkeyClient := valkeyConfig.CreateValkeyClient()

	// Test connection
	_, err = valkeyClient.Ping(ctx).Result()
	if err != nil {
		logger.Fatalf("Failed to connect to Valkey: %v", err)
	}
	logger.Println("Successfully connected to Valkey!")

	// Create SMS queue
	queueConfig := &queue.ValkeySMSQueueConfig{
		MaxSendRate: getEnvAsInt("SMS_MAX_SEND_RATE", 10),
		BurstSize:   getEnvAsInt("SMS_BURST_SIZE", 50),
		RetryDelay:  getEnvAsInt("SMS_RETRY_DELAY", 5),
		MaxRetries:  getEnvAsInt("SMS_MAX_RETRIES", 3),
	}
	smsQueue := queue.NewValkeySMSQueue(valkeyClient, logger, queueConfig)

	// Start burst refill
	go smsQueue.RefillBurst(ctx)

	// Start queue processor
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		smsQueue.ProcessQueue(ctx, func(ctx context.Context, sms *models.SMS) error {
			logger.Printf("Processing SMS: ID=%s, To=%s, From=%s, Message=%s",
				sms.ID, sms.To, sms.From, sms.Message)
			
			// Simulate processing time
			time.Sleep(100 * time.Millisecond)
			
			return nil
		})
	}()

	// Send test messages
	logger.Println("Sending test messages...")
	for i := 0; i < 20; i++ {
		sms := &models.SMS{
			ID:      fmt.Sprintf("test-%d", i),
			To:      fmt.Sprintf("+1234567%04d", i),
			From:    "+9876543210",
			Message: fmt.Sprintf("Test message %d", i),
			Status:  models.SMSStatusPending,
		}

		// Alternate between normal and high priority
		priority := 0
		if i%3 == 0 {
			priority = 1
			logger.Printf("Sending high priority message %d", i)
		}

		err := smsQueue.Enqueue(ctx, sms, priority)
		if err != nil {
			logger.Printf("Error enqueueing message %d: %v", i, err)
		}

		// Add a small delay between messages
		time.Sleep(50 * time.Millisecond)
	}

	// Monitor queue stats
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				stats, err := smsQueue.GetQueueStats(ctx)
				if err != nil {
					logger.Printf("Error getting queue stats: %v", err)
					continue
				}
				logger.Printf("Queue stats: Queued=%d, Processing=%d, Failed=%d, Burst=%d",
					stats["queued"], stats["processing"], stats["failed"], stats["burst"])
			case <-ctx.Done():
				return
			}
		}
	}()

	// Wait for termination signal
	logger.Println("Test is running. Press Ctrl+C to stop.")
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	// Graceful shutdown
	logger.Println("Shutting down...")
	cancel()
	
	// Wait for queue processor to finish
	wg.Wait()
	
	// Close Valkey client
	if err := valkeyClient.Close(); err != nil {
		logger.Printf("Error closing Valkey client: %v", err)
	}
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// getEnvAsInt gets an environment variable as an integer or returns a default value
func getEnvAsInt(key string, defaultValue int) int {
	valueStr := getEnv(key, "")
	if valueStr == "" {
		return defaultValue
	}
	value := 0
	fmt.Sscanf(valueStr, "%d", &value)
	return value
}
