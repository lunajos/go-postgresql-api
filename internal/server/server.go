package server

import (
	"database/sql"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/raging-racoons/api/internal/api"
	"github.com/raging-racoons/api/internal/config"
	"github.com/raging-racoons/api/internal/models"
)

// New creates a new HTTP server
func New(cfg *config.Config, db *sql.DB, version string, logger *log.Logger) *http.Server {
	// Create router
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

	// Create repositories
	itemRepo := models.NewItemRepository(db)

	// Create API handlers
	healthHandler := api.NewHealthHandler(version)
	itemHandler := api.NewItemHandler(itemRepo)

	// Routes
	r.Get("/health", healthHandler.Health)
	r.Post("/items", itemHandler.Create)

	// Create server
	return &http.Server{
		Addr:         cfg.Server.Address(),
		Handler:      r,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}
}
