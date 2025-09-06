package config

import (
	"fmt"
	"time"

	"github.com/joho/godotenv"
)

// ElasticsearchConfig holds configuration for Elasticsearch
type ElasticsearchConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	Scheme   string
	Timeout  time.Duration

	// Indices configuration
	LogsIndex    string
	MetricsIndex string

	// Logging configuration
	LogLevel            string
	BatchSize           int
	FlushInterval       time.Duration
	EnableRequestLogging bool
}

// LoadElasticsearchConfig loads Elasticsearch configuration from environment variables
func LoadElasticsearchConfig() (*ElasticsearchConfig, error) {
	// Load .env file if it exists
	_ = godotenv.Load()

	// Parse flush interval
	flushIntervalStr := getEnv("ES_FLUSH_INTERVAL", "5s")
	flushInterval, err := time.ParseDuration(flushIntervalStr)
	if err != nil {
		return nil, fmt.Errorf("invalid ES_FLUSH_INTERVAL: %w", err)
	}

	// Parse timeout
	timeoutStr := getEnv("ES_TIMEOUT", "10s")
	timeout, err := time.ParseDuration(timeoutStr)
	if err != nil {
		return nil, fmt.Errorf("invalid ES_TIMEOUT: %w", err)
	}

	config := &ElasticsearchConfig{
		Host:                getEnv("ES_HOST", "192.168.1.195"),
		Port:                getEnv("ES_PORT", "9200"),
		Username:            getEnv("ES_USERNAME", ""),
		Password:            getEnv("ES_PASSWORD", ""),
		Scheme:              getEnv("ES_SCHEME", "http"),
		Timeout:             timeout,
		LogsIndex:           getEnv("ES_LOGS_INDEX", "raging-racoons-logs"),
		MetricsIndex:        getEnv("ES_METRICS_INDEX", "raging-racoons-metrics"),
		LogLevel:            getEnv("ES_LOG_LEVEL", "info"),
		BatchSize:           getEnvAsInt("ES_BATCH_SIZE", 100),
		FlushInterval:       flushInterval,
		EnableRequestLogging: getEnvAsBool("ES_ENABLE_REQUEST_LOGGING", false),
	}

	return config, nil
}

// Address returns the Elasticsearch address as a string
func (c ElasticsearchConfig) Address() string {
	return fmt.Sprintf("%s://%s:%s", c.Scheme, c.Host, c.Port)
}
