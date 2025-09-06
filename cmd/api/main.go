package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/raging-racoons/api/internal/config"
	"github.com/raging-racoons/api/internal/database"
	"github.com/raging-racoons/api/internal/observability"
	"github.com/raging-racoons/api/internal/server"
	"github.com/redis/go-redis/v9"
)

var (
	version = "dev"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize logger
	logger := log.New(os.Stdout, "", log.LstdFlags)
	logger.Printf("Starting API server version %s", version)

	// Connect to database
	logger.Println("Connecting to database...")
	// First create a standard database connection
	db, err := database.NewConnection(cfg.Database)
	if err != nil {
		logger.Fatalf("Failed to connect to database: %v", err)
	}
	
	// We'll use this as our database interface, which might be wrapped with metrics later
	var dbInterface interface{} = db
	
	// Make sure to close the underlying database connection when we're done
	defer func() {
		switch typedDB := dbInterface.(type) {
		case *sql.DB:
			typedDB.Close()
		case *database.MetricsDB:
			typedDB.DB.Close()
		}
	}()

	// Run migrations if enabled
	if cfg.RunMigrations {
		logger.Println("Running database migrations...")
		if err := database.RunMigrations(db, cfg.Database); err != nil {
			logger.Fatalf("Failed to run migrations: %v", err)
		}
		logger.Println("Database migrations completed successfully")
	} else {
		logger.Println("Database migrations skipped (RUN_MIGRATIONS=false)")
	}

	// Initialize Redis client if Valkey is configured
	var redisClient *redis.Client
	valkeyConfig, err := config.LoadValkeyConfig()
	if err != nil {
		logger.Printf("Warning: Failed to load Valkey configuration: %v", err)
	} else {
		redisClient = valkeyConfig.CreateValkeyClient()
		// Test connection
		ctxPing, cancelPing := context.WithTimeout(context.Background(), 5*time.Second)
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

	// Initialize observability components if Elasticsearch is configured
	var obs *observability.ObservabilityComponents
	if cfg.Elasticsearch != nil {
		logger.Println("Initializing observability components...")
		obs, err = observability.NewObservabilityComponents(cfg.Elasticsearch, "api-service", db, redisClient)
		if err != nil {
			logger.Printf("Warning: Failed to initialize observability components: %v", err)
			logger.Println("Continuing without Elasticsearch logging and metrics")
		} else {
			logger.Println("Observability components initialized successfully")
			defer obs.Close()
			
			// Wrap database with metrics if observability is available
			if obs.MetricsCollector != nil && obs.Logger != nil {
				logger.Println("Wrapping database connection with metrics")
				metricsDB := database.NewMetricsDB(db, obs.MetricsCollector, obs.Logger)
				dbInterface = metricsDB
			}
		}
	}

	// Initialize server
	srvComponents := server.New(cfg, dbInterface, redisClient, version, logger)

	// Start server in a goroutine
	go func() {
		logger.Printf("Server listening on %s", cfg.Server.Address())
		if err := srvComponents.Server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("Server failed: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Println("Shutting down server...")

	// Create context with timeout for shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Attempt graceful shutdown
	if err := srvComponents.Server.Shutdown(ctx); err != nil {
		logger.Fatalf("Server forced to shutdown: %v", err)
	}
	
	// Close observability components if available
	if srvComponents.Observability != nil {
		srvComponents.Observability.Close()
	}

	logger.Println("Server exited properly")
}
