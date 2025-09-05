package server

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/raging-racoons/api/internal/config"
	"github.com/raging-racoons/api/internal/router"
)

// New creates a new HTTP server
func New(cfg *config.Config, db *sql.DB, version string, logger *log.Logger) *http.Server {
	// Create router with all routes configured
	r := router.New(cfg, db, version, logger)

	// Create server
	return &http.Server{
		Addr:         cfg.Server.Address(),
		Handler:      r.Handler(),
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}
}
