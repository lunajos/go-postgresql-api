package observability

import (
	"database/sql"
	"time"

	"github.com/raging-racoons/api/internal/config"
	"github.com/redis/go-redis/v9"
)

// ObservabilityComponents holds all observability components
type ObservabilityComponents struct {
	Logger          *Logger
	MetricsCollector *MetricsCollector
	APMTracer       *APMTracer
}

// NewObservabilityComponents creates new observability components
func NewObservabilityComponents(esCfg *config.ElasticsearchConfig, serviceName string, db *sql.DB, redisClient *redis.Client) (*ObservabilityComponents, error) {
	// Create logger
	logger, err := NewLogger(esCfg, serviceName)
	if err != nil {
		return nil, err
	}

	// Create metrics collector
	metricsCollector, err := NewMetricsCollector(esCfg, serviceName, logger, db, redisClient)
	if err != nil {
		logger.Close()
		return nil, err
	}

	// Create index templates
	if err := logger.CreateIndexTemplate(); err != nil {
		logger.Warn("Failed to create logs index template", map[string]interface{}{
			"error": err.Error(),
		})
	}

	// Create APM tracer if configuration is available
	var apmTracer *APMTracer
	cfg, err := config.Load()
	if err == nil && cfg.APM != nil {
		apmTracer = NewAPMTracer(cfg.APM)
		if apmTracer != nil {
			logger.Info("APM tracer initialized", map[string]interface{}{
				"service_name": cfg.APM.ServiceName,
				"environment": cfg.APM.Environment,
			})
		}
	}

	// Start metrics collection
	metricsCollector.StartMetricsCollection(30 * time.Second)

	return &ObservabilityComponents{
		Logger:          logger,
		MetricsCollector: metricsCollector,
		APMTracer:       apmTracer,
	}, nil
}

// Close closes all observability components
func (c *ObservabilityComponents) Close() {
	if c.MetricsCollector != nil {
		c.MetricsCollector.Close()
	}
	
	if c.APMTracer != nil {
		c.APMTracer.Close()
	}
	
	if c.Logger != nil {
		c.Logger.Close()
	}
}
