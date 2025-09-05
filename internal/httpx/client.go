package httpx

import (
	"net/http"
	"time"

	"github.com/hashicorp/go-retryablehttp"
)

// ClientConfig holds configuration for the HTTP client
type ClientConfig struct {
	Timeout         time.Duration
	RetryMax        int
	RetryWaitMin    time.Duration
	RetryWaitMax    time.Duration
	RetryJitter     float64
	EnableLogging   bool
}

// DefaultClientConfig returns a default client configuration
func DefaultClientConfig() ClientConfig {
	return ClientConfig{
		Timeout:       30 * time.Second,
		RetryMax:      3,
		RetryWaitMin:  1 * time.Second,
		RetryWaitMax:  5 * time.Second,
		RetryJitter:   0.1,
		EnableLogging: false,
	}
}

// NewClient creates a new HTTP client with retry capabilities
func NewClient(config ClientConfig) *http.Client {
	retryClient := retryablehttp.NewClient()
	retryClient.RetryMax = config.RetryMax
	retryClient.RetryWaitMin = config.RetryWaitMin
	retryClient.RetryWaitMax = config.RetryWaitMax
	retryClient.RetryJitter = config.RetryJitter
	
	// Configure standard client
	retryClient.HTTPClient.Timeout = config.Timeout
	
	// Disable logging if not enabled
	if !config.EnableLogging {
		retryClient.Logger = nil
	}
	
	// Return the standard client
	return retryClient.StandardClient()
}
