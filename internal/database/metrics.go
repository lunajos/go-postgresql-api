package database

import (
	"context"
	"database/sql"
	"time"

	"github.com/raging-racoons/api/internal/observability"
)

// MetricsDB is a wrapper around sql.DB that collects metrics
type MetricsDB struct {
	*sql.DB
	metrics *observability.MetricsCollector
	logger  *observability.Logger
}

// NewMetricsDB creates a new MetricsDB
func NewMetricsDB(db *sql.DB, metrics *observability.MetricsCollector, logger *observability.Logger) *MetricsDB {
	return &MetricsDB{
		DB:      db,
		metrics: metrics,
		logger:  logger,
	}
}

// ExecContext executes a query without returning any rows
func (db *MetricsDB) ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	start := time.Now()
	result, err := db.DB.ExecContext(ctx, query, args...)
	duration := time.Since(start)
	
	// Record metrics
	db.recordMetrics("exec", query, duration, err)
	
	return result, err
}

// QueryContext executes a query that returns rows
func (db *MetricsDB) QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	start := time.Now()
	rows, err := db.DB.QueryContext(ctx, query, args...)
	duration := time.Since(start)
	
	// Record metrics
	db.recordMetrics("query", query, duration, err)
	
	return rows, err
}

// QueryRowContext executes a query that returns a single row
func (db *MetricsDB) QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row {
	start := time.Now()
	row := db.DB.QueryRowContext(ctx, query, args...)
	duration := time.Since(start)
	
	// Record metrics
	db.recordMetrics("query_row", query, duration, nil)
	
	return row
}

// BeginTx starts a transaction
func (db *MetricsDB) BeginTx(ctx context.Context, opts *sql.TxOptions) (*MetricsTx, error) {
	start := time.Now()
	tx, err := db.DB.BeginTx(ctx, opts)
	duration := time.Since(start)
	
	// Record metrics
	db.recordMetrics("begin_tx", "", duration, err)
	
	if err != nil {
		return nil, err
	}
	
	return &MetricsTx{
		Tx:      tx,
		metrics: db.metrics,
		logger:  db.logger,
	}, nil
}

// recordMetrics records metrics for a database operation
func (db *MetricsDB) recordMetrics(op, query string, duration time.Duration, err error) {
	// Record operation duration
	db.metrics.RecordMetric("histogram", "postgres.query.duration_ms", duration.Milliseconds(), map[string]interface{}{
		"operation": op,
	})
	
	// Record operation count
	db.metrics.RecordMetric("counter", "postgres.query.count", 1, map[string]interface{}{
		"operation": op,
	})
	
	// Record errors
	if err != nil {
		db.metrics.RecordMetric("counter", "postgres.query.errors", 1, map[string]interface{}{
			"operation": op,
		})
		
		// Log error
		if db.logger != nil {
			db.logger.Error("Database error", map[string]interface{}{
				"operation": op,
				"error":     err.Error(),
				"duration":  duration.Milliseconds(),
			})
		}
	}
}

// MetricsTx is a wrapper around sql.Tx that collects metrics
type MetricsTx struct {
	*sql.Tx
	metrics *observability.MetricsCollector
	logger  *observability.Logger
}

// ExecContext executes a query within a transaction
func (tx *MetricsTx) ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	start := time.Now()
	result, err := tx.Tx.ExecContext(ctx, query, args...)
	duration := time.Since(start)
	
	// Record metrics
	tx.recordMetrics("tx_exec", query, duration, err)
	
	return result, err
}

// QueryContext executes a query within a transaction
func (tx *MetricsTx) QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	start := time.Now()
	rows, err := tx.Tx.QueryContext(ctx, query, args...)
	duration := time.Since(start)
	
	// Record metrics
	tx.recordMetrics("tx_query", query, duration, err)
	
	return rows, err
}

// QueryRowContext executes a query within a transaction
func (tx *MetricsTx) QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row {
	start := time.Now()
	row := tx.Tx.QueryRowContext(ctx, query, args...)
	duration := time.Since(start)
	
	// Record metrics
	tx.recordMetrics("tx_query_row", query, duration, nil)
	
	return row
}

// Commit commits the transaction
func (tx *MetricsTx) Commit() error {
	start := time.Now()
	err := tx.Tx.Commit()
	duration := time.Since(start)
	
	// Record metrics
	tx.recordMetrics("tx_commit", "", duration, err)
	
	return err
}

// Rollback rolls back the transaction
func (tx *MetricsTx) Rollback() error {
	start := time.Now()
	err := tx.Tx.Rollback()
	duration := time.Since(start)
	
	// Record metrics
	tx.recordMetrics("tx_rollback", "", duration, err)
	
	return err
}

// recordMetrics records metrics for a transaction operation
func (tx *MetricsTx) recordMetrics(op, query string, duration time.Duration, err error) {
	// Record operation duration
	tx.metrics.RecordMetric("histogram", "postgres.query.duration_ms", duration.Milliseconds(), map[string]interface{}{
		"operation": op,
	})
	
	// Record operation count
	tx.metrics.RecordMetric("counter", "postgres.query.count", 1, map[string]interface{}{
		"operation": op,
	})
	
	// Record errors
	if err != nil {
		tx.metrics.RecordMetric("counter", "postgres.query.errors", 1, map[string]interface{}{
			"operation": op,
		})
		
		// Log error
		if tx.logger != nil {
			tx.logger.Error("Database transaction error", map[string]interface{}{
				"operation": op,
				"error":     err.Error(),
				"duration":  duration.Milliseconds(),
			})
		}
	}
}
