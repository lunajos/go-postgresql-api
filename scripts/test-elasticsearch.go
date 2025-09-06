package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/raging-racoons/api/internal/config"
	"github.com/raging-racoons/api/internal/database"
	"github.com/raging-racoons/api/internal/observability"
	"github.com/redis/go-redis/v9"
)

func main() {
	// Create standard logger for startup
	stdLogger := log.New(os.Stdout, "[ES Test] ", log.LstdFlags)

	// Create context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Load configuration
	stdLogger.Println("Loading configuration...")
	cfg, err := config.Load()
	if err != nil {
		stdLogger.Fatalf("Failed to load configuration: %v", err)
	}

	// Check if Elasticsearch is configured
	if cfg.Elasticsearch == nil {
		stdLogger.Fatalf("Elasticsearch configuration not found. Please check your .env file.")
	}

	stdLogger.Printf("Elasticsearch configuration found: %s:%s", cfg.Elasticsearch.Host, cfg.Elasticsearch.Port)

	// Connect to database
	stdLogger.Println("Connecting to database...")
	db, err := database.NewConnection(cfg.Database)
	if err != nil {
		stdLogger.Printf("Warning: Failed to connect to database: %v", err)
		stdLogger.Println("Continuing without database metrics")
		db = nil
	} else {
		defer db.Close()
		stdLogger.Println("Successfully connected to database")
	}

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

	// Initialize observability components
	stdLogger.Println("Initializing observability components...")
	obs, err := observability.NewObservabilityComponents(cfg.Elasticsearch, "test-service", db, redisClient)
	if err != nil {
		stdLogger.Fatalf("Failed to initialize observability components: %v", err)
	}
	defer obs.Close()

	// Test logging
	stdLogger.Println("Testing logging...")
	obs.Logger.Info("Test info message", map[string]interface{}{
		"test": true,
		"time": time.Now().String(),
	})
	
	obs.Logger.Warn("Test warning message", map[string]interface{}{
		"test": true,
		"time": time.Now().String(),
	})
	
	obs.Logger.Error("Test error message", map[string]interface{}{
		"test": true,
		"time": time.Now().String(),
		"error": "This is a test error",
	})

	// Test metrics
	stdLogger.Println("Testing metrics collection...")
	
	// Record some test metrics
	obs.MetricsCollector.RecordMetric("counter", "test.counter", 1, map[string]interface{}{
		"test": true,
	})
	
	obs.MetricsCollector.RecordMetric("gauge", "test.gauge", 42.5, map[string]interface{}{
		"test": true,
	})
	
	obs.MetricsCollector.RecordMetric("histogram", "test.histogram", 100, map[string]interface{}{
		"test": true,
		"bucket": "100-200",
	})

	// Collect system metrics
	stdLogger.Println("Collecting system metrics...")
	obs.MetricsCollector.CollectSystemMetrics()
	
	// Collect database metrics if available
	if db != nil {
		stdLogger.Println("Collecting PostgreSQL metrics...")
		obs.MetricsCollector.CollectPostgresMetrics()
	}
	
	// Collect Valkey metrics if available
	if redisClient != nil {
		stdLogger.Println("Collecting Valkey metrics...")
		obs.MetricsCollector.CollectValkeyMetrics()
	}

	// Force flush logs and metrics
	stdLogger.Println("Flushing logs and metrics...")
	if err := obs.Logger.Flush(); err != nil {
		stdLogger.Printf("Error flushing logs: %v", err)
	}
	
	if err := obs.MetricsCollector.Flush(); err != nil {
		stdLogger.Printf("Error flushing metrics: %v", err)
	}

	stdLogger.Println("Test completed successfully!")
	fmt.Println("\nTo verify the data in Elasticsearch, run the following commands:")
	fmt.Printf("curl -X GET \"http://%s:%s/%s/_search?pretty\"\n", cfg.Elasticsearch.Host, cfg.Elasticsearch.Port, cfg.Elasticsearch.LogsIndex)
	fmt.Printf("curl -X GET \"http://%s:%s/%s/_search?pretty\"\n", cfg.Elasticsearch.Host, cfg.Elasticsearch.Port, cfg.Elasticsearch.MetricsIndex)
}
