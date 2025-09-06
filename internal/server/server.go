package server

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/raging-racoons/api/internal/config"
	"github.com/raging-racoons/api/internal/database"
	"github.com/raging-racoons/api/internal/observability"
	"github.com/raging-racoons/api/internal/router"
	"github.com/redis/go-redis/v9"
)

// ServerComponents holds all server components
type ServerComponents struct {
	Server      *http.Server
	Observability *observability.ObservabilityComponents
}

// New creates a new HTTP server with observability components
func New(cfg *config.Config, db interface{}, redisClient *redis.Client, version string, logger *log.Logger) *ServerComponents {
	// Initialize observability components if Elasticsearch is configured
	var obs *observability.ObservabilityComponents
	var err error
	
	if cfg.Elasticsearch != nil {
		// Use the standard sql.DB for observability initialization
		var sqlDB *sql.DB
		switch typedDB := db.(type) {
		case *sql.DB:
			sqlDB = typedDB
		case *database.MetricsDB:
			sqlDB = typedDB.DB
		}
		
		obs, err = observability.NewObservabilityComponents(cfg.Elasticsearch, "api-service", sqlDB, redisClient)
		if err != nil {
			logger.Printf("Failed to initialize observability components: %v", err)
			logger.Println("Continuing without Elasticsearch logging and metrics")
		}
	}

	// Create router with all routes configured
	r := router.New(cfg, db, version, logger)
	
	// Add observability middleware if available
	if obs != nil {
		r.UseObservability(obs)
	}

	// Create server
	srv := &http.Server{
		Addr:         cfg.Server.Address(),
		Handler:      r.Handler(),
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}
	
	return &ServerComponents{
		Server:      srv,
		Observability: obs,
	}
}
