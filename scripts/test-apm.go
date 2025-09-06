package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/raging-racoons/api/internal/config"
	"github.com/raging-racoons/api/internal/observability"
	"go.elastic.co/apm/module/apmhttp/v2"
	"go.elastic.co/apm/v2"
)

func main() {
	// Create logger for startup
	logger := log.New(os.Stdout, "[APM Test] ", log.LstdFlags)

	// Create context with cancellation
	_, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Load configuration
	logger.Println("Loading configuration...")
	cfg, err := config.Load()
	if err != nil {
		logger.Fatalf("Failed to load configuration: %v", err)
	}

	// Check if APM is configured
	if cfg.APM == nil {
		logger.Fatalf("APM configuration not found. Please check your .env file.")
	}

	logger.Printf("APM configuration found: %s", cfg.APM.ServerURL)

	// Connect to database
	logger.Println("Connecting to database...")
	db, err := sql.Open("postgres", cfg.Database.ConnectionString())
	if err != nil {
		logger.Printf("Warning: Failed to connect to database: %v", err)
		logger.Println("Continuing without database metrics")
		db = nil
	} else {
		defer db.Close()
		logger.Println("Successfully connected to database")
	}

	// Initialize observability components
	logger.Println("Initializing observability components...")
	obs, err := observability.NewObservabilityComponents(cfg.Elasticsearch, "test-apm-service", db, nil)
	if err != nil {
		logger.Fatalf("Failed to initialize observability components: %v", err)
	}
	defer obs.Close()

	// Check if APM tracer is available
	if obs.APMTracer == nil {
		logger.Fatalf("APM tracer not initialized")
	}

	logger.Println("APM tracer initialized successfully")

	// Test manual transaction creation
	testManualTransaction(obs.APMTracer, logger)

	// Test HTTP instrumentation
	testHTTPInstrumentation(obs.APMTracer, logger)

	// Test database instrumentation if database is available
	if db != nil {
		testDatabaseInstrumentation(obs.APMTracer, db, logger)
	}

	logger.Println("Test completed successfully!")
	logger.Println("To view the APM data, open the Kibana APM app at: http://192.168.1.195:5601/app/apm")
}

func testManualTransaction(tracer *observability.APMTracer, logger *log.Logger) {
	logger.Println("Testing manual transaction creation...")

	// Start a new transaction
	tx, ctx := tracer.StartTransaction("test-transaction", "test")
	defer tx.End()

	// Add some spans
	span1, spanCtx1 := apm.StartSpan(ctx, "operation1", "test")
	time.Sleep(100 * time.Millisecond)
	span1.End()

	span2, _ := apm.StartSpan(ctx, "operation2", "test")
	time.Sleep(200 * time.Millisecond)
	span2.End()
	
	// Use the span context to create a child span
	childSpan, _ := apm.StartSpan(spanCtx1, "child-operation", "test")
	time.Sleep(50 * time.Millisecond)
	childSpan.End()

	// Test error capturing
	err := fmt.Errorf("test error")
	tracer.CaptureError(ctx, err)

	logger.Println("Manual transaction test completed")
}

func testHTTPInstrumentation(tracer *observability.APMTracer, logger *log.Logger) {
	logger.Println("Testing HTTP instrumentation...")

	// Create a simple HTTP handler
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hello, APM!"))
	})

	// Wrap the handler with APM
	wrappedHandler := apmhttp.Wrap(handler)

	// Create a test server
	server := &http.Server{
		Addr:    ":8888",
		Handler: wrappedHandler,
	}

	// Start the server in a goroutine
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Printf("Server error: %v", err)
		}
	}()

	// Wait for the server to start
	time.Sleep(100 * time.Millisecond)

	// Make a request to the server
	resp, err := http.Get("http://localhost:8888")
	if err != nil {
		logger.Printf("Error making request: %v", err)
	} else {
		defer resp.Body.Close()
		logger.Printf("Response status: %s", resp.Status)
	}

	// Shutdown the server
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	server.Shutdown(ctx)

	logger.Println("HTTP instrumentation test completed")
}

func testDatabaseInstrumentation(tracer *observability.APMTracer, db *sql.DB, logger *log.Logger) {
	logger.Println("Testing database instrumentation...")

	// Wrap the database with APM
	wrappedDB := tracer.WrapDB(db)

	// Execute a simple query
	ctx := context.Background()
	rows, err := wrappedDB.QueryContext(ctx, "SELECT 1")
	if err != nil {
		logger.Printf("Error executing query: %v", err)
	} else {
		defer rows.Close()
		logger.Println("Query executed successfully")
	}

	// Test transaction
	tx, err := wrappedDB.BeginTx(ctx, nil)
	if err != nil {
		logger.Printf("Error starting transaction: %v", err)
	} else {
		// Execute a query in the transaction
		_, err := tx.ExecContext(ctx, "SELECT 1")
		if err != nil {
			logger.Printf("Error executing query in transaction: %v", err)
			tx.Rollback()
		} else {
			// Commit the transaction
			err := tx.Commit()
			if err != nil {
				logger.Printf("Error committing transaction: %v", err)
			} else {
				logger.Println("Transaction committed successfully")
			}
		}
	}

	logger.Println("Database instrumentation test completed")
}
