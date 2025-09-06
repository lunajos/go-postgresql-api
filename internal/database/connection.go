package database

import (
	"database/sql"

	"github.com/raging-racoons/api/internal/config"
	"github.com/raging-racoons/api/internal/observability"
)

// CreateConnection creates a new database connection
// This is an alias for NewConnection to avoid duplication
func CreateConnection(cfg config.DatabaseConfig) (*sql.DB, error) {
	return NewConnection(cfg)
}

// NewMetricsConnection creates a new database connection with metrics
func NewMetricsConnection(cfg config.DatabaseConfig, metrics *observability.MetricsCollector, logger *observability.Logger) (*MetricsDB, error) {
	db, err := NewConnection(cfg)
	if err != nil {
		return nil, err
	}

	return NewMetricsDB(db, metrics, logger), nil
}

// GetDB returns either a MetricsDB or a regular sql.DB depending on whether metrics are available
func GetDB(cfg config.DatabaseConfig, obs *observability.ObservabilityComponents) (interface{}, error) {
	if obs != nil && obs.MetricsCollector != nil && obs.Logger != nil {
		return NewMetricsConnection(cfg, obs.MetricsCollector, obs.Logger)
	}
	return NewConnection(cfg)
}
