package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/raging-racoons/api/internal/config"
	"github.com/raging-racoons/api/internal/database"
	"github.com/raging-racoons/api/internal/models"
	"github.com/raging-racoons/api/internal/observability"
	"github.com/raging-racoons/api/internal/service"
	"github.com/redis/go-redis/v9"
)

func main() {
	// Create standard logger for startup
	stdLogger := log.New(os.Stdout, "[SMS Service] ", log.LstdFlags)

	// Create context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Load configuration
	stdLogger.Println("Loading configuration...")
	cfg, err := config.Load()
	if err != nil {
		stdLogger.Fatalf("Failed to load configuration: %v", err)
	}

	// Connect to database
	stdLogger.Println("Connecting to database...")
	db, err := database.NewConnection(cfg.Database)
	if err != nil {
		stdLogger.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize Redis client if Valkey is configured
	var redisClient *redis.Client
	valkeyConfig, err := config.LoadValkeyConfig()
	if err != nil {
		stdLogger.Printf("Warning: Failed to load Valkey configuration: %v", err)
	} else {
		redisClient = valkeyConfig.CreateValkeyClient()
		// Test connection
		ctxPing, cancelPing := context.WithTimeout(ctx, 5*time.Second)
		defer cancelPing()
		
		_, err := redisClient.Ping(ctxPing).Result()
		if err != nil {
			stdLogger.Printf("Warning: Failed to connect to Valkey: %v", err)
			redisClient = nil
		} else {
			stdLogger.Println("Successfully connected to Valkey")
			defer redisClient.Close()
		}
	}

	// Initialize observability components if Elasticsearch is configured
	var obs *observability.ObservabilityComponents
	if cfg.Elasticsearch != nil {
		stdLogger.Println("Initializing observability components...")
		obs, err = observability.NewObservabilityComponents(cfg.Elasticsearch, "sms-service", db, redisClient)
		if err != nil {
			stdLogger.Printf("Warning: Failed to initialize observability components: %v", err)
			stdLogger.Println("Continuing without Elasticsearch logging and metrics")
		} else {
			defer obs.Close()
			stdLogger.Println("Observability components initialized successfully")
		}
	}

	// Create SMS service with enhanced logging if available
	stdLogger.Println("Initializing SMS service...")
	// We need to use standard logger since the service expects *log.Logger
	smsService, err := service.NewSMSService(ctx, stdLogger)
	if err != nil {
		stdLogger.Fatalf("Failed to initialize SMS service: %v", err)
	}
	defer smsService.Close()

	// Start webhook processor
	stdLogger.Println("Starting webhook processor...")
	smsService.StartWebhookProcessor(ctx)

	// Start SMS queue processor
	stdLogger.Println("Starting SMS queue processor...")
	go smsService.StartProcessing(ctx, func(ctx context.Context, sms *models.SMS) error {
		// Log to both standard logger and Elasticsearch if available
		stdLogger.Printf("Processing SMS: ID=%s, To=%s, From=%s, Message=%s",
			sms.ID, sms.To, sms.From, sms.Message)
		
		// Also log to Elasticsearch if available
		if obs != nil && obs.Logger != nil {
			obs.Logger.Info("Processing SMS", map[string]interface{}{
				"sms.id": sms.ID,
				"sms.to": sms.To,
				"sms.from": sms.From,
				"sms.message": sms.Message,
			})
		}
		
		// Here you would actually send the SMS using the Sinch client
		// For now, we'll just simulate a successful send
		time.Sleep(100 * time.Millisecond) // Simulate network latency
		
		// Queue a webhook for delivery status (if configured)
		deliveryStatus := map[string]interface{}{
			"id":        sms.ID,
			"status":    "delivered",
			"timestamp": time.Now().Format(time.RFC3339),
		}
		
		// Get the SMS ID from the database
		dbSMS, err := smsService.SMSRepo.GetSMSByExternalID(ctx, sms.ID)
		if err != nil {
			stdLogger.Printf("Error getting SMS from database: %v", err)
			
			// Also log to Elasticsearch if available
			if obs != nil && obs.Logger != nil {
				obs.Logger.Error("Error getting SMS from database", map[string]interface{}{
					"error": err.Error(),
					"sms.id": sms.ID,
				})
			}
			return err
		}
		
		// Queue webhook if SMS was found
		if dbSMS != nil {
			var smsID uint = 1 // This would be the actual SMS ID from the database
			err = smsService.QueueWebhook(ctx, models.WebhookEventDeliveryReport, deliveryStatus, &smsID, nil, nil)
			if err != nil {
				stdLogger.Printf("Error queueing webhook: %v", err)
				
				// Also log to Elasticsearch if available
				if obs != nil && obs.Logger != nil {
					obs.Logger.Error("Error queueing webhook", map[string]interface{}{
						"error": err.Error(),
						"sms.id": sms.ID,
						"event": "delivery_report",
					})
				}
			}
		}
		
		return nil
	})

	// Example: Send an SMS
	exampleSMS := &models.SMS{
		ID:      "example-" + time.Now().Format("20060102150405"),
		To:      "+1234567890",
		From:    "+0987654321",
		Message: "Hello from the SMS service!",
		Status:  models.SMSStatusPending,
	}
	
	stdLogger.Println("Sending example SMS...")
	// Also log to Elasticsearch if available
	if obs != nil && obs.Logger != nil {
		obs.Logger.Info("Sending example SMS", map[string]interface{}{
			"sms.id": exampleSMS.ID,
			"sms.to": exampleSMS.To,
			"sms.from": exampleSMS.From,
		})
	}
	
	err = smsService.SendSMS(ctx, exampleSMS, 0)
	if err != nil {
		stdLogger.Printf("Error sending example SMS: %v", err)
		// Also log to Elasticsearch if available
		if obs != nil && obs.Logger != nil {
			obs.Logger.Error("Error sending example SMS", map[string]interface{}{
				"error": err.Error(),
				"sms.id": exampleSMS.ID,
			})
		}
	}

	// Wait for termination signal
	stdLogger.Println("SMS service is running. Press Ctrl+C to stop.")
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	// Graceful shutdown
	stdLogger.Println("Shutting down SMS service...")
	cancel()
	time.Sleep(1 * time.Second) // Give time for goroutines to clean up
}
