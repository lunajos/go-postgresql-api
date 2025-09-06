package config

import (
	"os"
	"time"
)

// APMConfig holds configuration for Elastic APM
type APMConfig struct {
	// ServerURL is the URL of the APM Server
	ServerURL string

	// ServiceName is the name of the service being monitored
	ServiceName string

	// ServiceVersion is the version of the service being monitored
	ServiceVersion string

	// Environment is the environment the service is running in (e.g., production, staging, development)
	Environment string

	// SecretToken is the secret token for APM Server authentication
	SecretToken string

	// Enabled determines whether APM is enabled
	Enabled bool

	// TransactionSampleRate is the sample rate for transactions (0.0 to 1.0)
	TransactionSampleRate float64

	// CaptureBody determines whether to capture HTTP request bodies
	CaptureBody string

	// CaptureHeaders determines whether to capture HTTP headers
	CaptureHeaders bool

	// StackTraceLimit is the maximum number of frames to capture in stack traces
	StackTraceLimit int

	// SpanFramesMinDuration is the minimum duration of a span for which to capture stack frames
	SpanFramesMinDuration time.Duration
}

// DefaultAPMConfig returns a default APM configuration
func DefaultAPMConfig() APMConfig {
	return APMConfig{
		ServerURL:             "http://localhost:8200",
		ServiceName:           "raging-racoons-api",
		ServiceVersion:        "dev",
		Environment:           "development",
		Enabled:               true,
		TransactionSampleRate: 1.0,
		CaptureBody:           "all",
		CaptureHeaders:        true,
		StackTraceLimit:       50,
		SpanFramesMinDuration: 5 * time.Millisecond,
	}
}

// LoadAPMConfig loads APM configuration from environment variables
func LoadAPMConfig() (APMConfig, error) {
	cfg := DefaultAPMConfig()

	// Load from environment variables
	if serverURL := os.Getenv("ELASTIC_APM_SERVER_URL"); serverURL != "" {
		cfg.ServerURL = serverURL
	}

	if serviceName := os.Getenv("ELASTIC_APM_SERVICE_NAME"); serviceName != "" {
		cfg.ServiceName = serviceName
	}

	if serviceVersion := os.Getenv("ELASTIC_APM_SERVICE_VERSION"); serviceVersion != "" {
		cfg.ServiceVersion = serviceVersion
	}

	if environment := os.Getenv("ELASTIC_APM_ENVIRONMENT"); environment != "" {
		cfg.Environment = environment
	}

	if secretToken := os.Getenv("ELASTIC_APM_SECRET_TOKEN"); secretToken != "" {
		cfg.SecretToken = secretToken
	}

	if enabled := os.Getenv("ELASTIC_APM_ENABLED"); enabled == "false" {
		cfg.Enabled = false
	}

	// Add APM configuration to the main config
	return cfg, nil
}
