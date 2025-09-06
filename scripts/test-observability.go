package main

import (
	"context"
	"database/sql"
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
	// Create logger for startup
	logger := log.New(os.Stdout, "[Observability Test] ", log.LstdFlags)

	// Create context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Load configuration
	logger.Println("Loading configuration...")
	cfg, err := config.Load()
	if err != nil {
		logger.Fatalf("Failed to load configuration: %v", err)
	}

	// Check if Elasticsearch is configured
	if cfg.Elasticsearch == nil {
		logger.Fatalf("Elasticsearch configuration not found. Please check your .env file.")
	}

	logger.Printf("Elasticsearch configuration found: %s:%s", cfg.Elasticsearch.Host, cfg.Elasticsearch.Port)

	// Connect to database
	logger.Println("Connecting to database...")
	db, err := database.NewConnection(cfg.Database)
	if err != nil {
		logger.Printf("Warning: Failed to connect to database: %v", err)
		logger.Println("Continuing without database metrics")
		db = nil
	} else {
		defer db.Close()
		logger.Println("Successfully connected to database")
	}

	// Initialize Redis client if Valkey is configured
	var redisClient *redis.Client
	valkeyConfig, err := config.LoadValkeyConfig()
	if err != nil {
		logger.Printf("Warning: Failed to load Valkey configuration: %v", err)
	} else {
		redisClient = valkeyConfig.CreateValkeyClient()
		// Test connection
		ctxPing, cancelPing := context.WithTimeout(ctx, 5*time.Second)
		defer cancelPing()
		
		_, err := redisClient.Ping(ctxPing).Result()
		if err != nil {
			logger.Printf("Warning: Failed to connect to Valkey: %v", err)
			redisClient = nil
		} else {
			logger.Println("Successfully connected to Valkey")
			defer redisClient.Close()
		}
	}

	// Initialize observability components
	logger.Println("Initializing observability components...")
	obs, err := observability.NewObservabilityComponents(cfg.Elasticsearch, "test-service", db, redisClient)
	if err != nil {
		logger.Fatalf("Failed to initialize observability components: %v", err)
	}
	defer obs.Close()

	// Test standard logging
	logger.Println("Testing standard logging...")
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

	// Test metrics collection
	logger.Println("Testing metrics collection...")
	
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
	logger.Println("Collecting system metrics...")
	obs.MetricsCollector.CollectSystemMetrics()
	
	// Test database metrics wrapper if database is available
	if db != nil {
		logger.Println("Testing database metrics wrapper...")
		
		// Create metrics-wrapped database
		metricsDB := database.NewMetricsDB(db, obs.MetricsCollector, obs.Logger)
		
		// Execute some test queries
		logger.Println("Executing test queries...")
		
		// Test simple query
		rows, err := metricsDB.QueryContext(ctx, "SELECT 1")
		if err != nil {
			logger.Printf("Error executing test query: %v", err)
		} else {
			rows.Close()
			logger.Println("Test query executed successfully")
		}
		
		// Test transaction
		logger.Println("Testing transaction...")
		tx, err := metricsDB.BeginTx(ctx, &sql.TxOptions{})
		if err != nil {
			logger.Printf("Error starting transaction: %v", err)
		} else {
			// Execute query in transaction
			_, err = tx.ExecContext(ctx, "SELECT 1")
			if err != nil {
				logger.Printf("Error executing query in transaction: %v", err)
				tx.Rollback()
			} else {
				// Commit transaction
				err = tx.Commit()
				if err != nil {
					logger.Printf("Error committing transaction: %v", err)
				} else {
					logger.Println("Transaction committed successfully")
				}
			}
		}
	}
	
	// Test Valkey metrics if available
	if redisClient != nil {
		logger.Println("Collecting Valkey metrics...")
		obs.MetricsCollector.CollectValkeyMetrics()
	}

	// Force flush logs and metrics
	logger.Println("Flushing logs and metrics...")
	if err := obs.Logger.Flush(); err != nil {
		logger.Printf("Error flushing logs: %v", err)
	}
	
	if err := obs.MetricsCollector.Flush(); err != nil {
		logger.Printf("Error flushing metrics: %v", err)
	}

	logger.Println("Test completed successfully!")
	fmt.Println("\nTo verify the data in Elasticsearch, run the following commands:")
	fmt.Printf("curl -X GET \"http://%s:%s/%s/_search?pretty\"\n", cfg.Elasticsearch.Host, cfg.Elasticsearch.Port, cfg.Elasticsearch.LogsIndex)
	fmt.Printf("curl -X GET \"http://%s:%s/%s/_search?pretty\"\n", cfg.Elasticsearch.Host, cfg.Elasticsearch.Port, cfg.Elasticsearch.MetricsIndex)
}
