package config

import (
	"fmt"
	"strings"

	"github.com/joho/godotenv"
	"github.com/raging-racoons/api/internal/sms/sinch"
)

// SMSConfig holds configuration for SMS services
type SMSConfig struct {
	Provider        string
	Sinch           SinchConfig
	DefaultFrom     string
	DefaultTimeout  int
	EnableWebhooks  bool
	WebhookEndpoint string
}

// SinchConfig holds configuration for the Sinch SMS provider
type SinchConfig struct {
	Region         sinch.Region
	ServicePlanID  string
	APIToken       string
	AuthType       sinch.AuthType
	DefaultFrom    string
	DefaultTimeout int
}

// LoadSMSConfig loads SMS configuration from environment variables
func LoadSMSConfig() (*SMSConfig, error) {
	// Load .env file if it exists
	_ = godotenv.Load()
	config := &SMSConfig{
		Provider:        getEnv("SMS_PROVIDER", "sinch"),
		DefaultFrom:     getEnv("SMS_DEFAULT_FROM", ""),
		DefaultTimeout:  getEnvAsInt("SMS_DEFAULT_TIMEOUT", 300),
		EnableWebhooks:  getEnvAsBool("SMS_ENABLE_WEBHOOKS", false),
		WebhookEndpoint: getEnv("SMS_WEBHOOK_ENDPOINT", ""),
	}

	// Load Sinch configuration
	regionStr := getEnv("SINCH_REGION", "us")
	region := sinch.Region(strings.ToLower(regionStr))
	if region != sinch.RegionUS && region != sinch.RegionEU {
		return nil, fmt.Errorf("invalid Sinch region: %s", regionStr)
	}

	authTypeStr := getEnv("SINCH_AUTH_TYPE", "api_token")
	authType := sinch.AuthType(strings.ToLower(authTypeStr))
	if authType != sinch.APITokenAuth && authType != sinch.BasicAuth {
		return nil, fmt.Errorf("invalid Sinch auth type: %s", authTypeStr)
	}

	config.Sinch = SinchConfig{
		Region:         region,
		ServicePlanID:  getEnv("SINCH_SERVICE_PLAN_ID", ""),
		APIToken:       getEnv("SINCH_API_TOKEN", ""),
		AuthType:       authType,
		DefaultFrom:    getEnv("SINCH_DEFAULT_FROM", config.DefaultFrom),
		DefaultTimeout: getEnvAsInt("SINCH_DEFAULT_TIMEOUT", config.DefaultTimeout),
	}

	// Validate required fields
	if config.Provider == "sinch" {
		if config.Sinch.APIToken == "" {
			return nil, fmt.Errorf("SINCH_API_TOKEN is required")
		}

		if config.Sinch.AuthType == sinch.BasicAuth && config.Sinch.ServicePlanID == "" {
			return nil, fmt.Errorf("SINCH_SERVICE_PLAN_ID is required for basic auth")
		}
	}

	return config, nil
}

// CreateSinchTokenSource creates a token source for Sinch authentication
func (c *SinchConfig) CreateSinchTokenSource() (sinch.TokenSource, error) {
	switch c.AuthType {
	case sinch.APITokenAuth:
		return sinch.NewAPITokenSource(c.APIToken), nil
	case sinch.BasicAuth:
		return sinch.NewBasicAuthSource(c.ServicePlanID, c.APIToken), nil
	default:
		return nil, fmt.Errorf("unsupported auth type: %s", c.AuthType)
	}
}


// CreateSinchClient creates a new Sinch client
func (c *SinchConfig) CreateSinchClient() (*sinch.Client, error) {
	tokenSource, err := c.CreateSinchTokenSource()
	if err != nil {
		return nil, err
	}

	return sinch.NewClient(
		sinch.WithRegion(c.Region),
		sinch.WithTokenSource(tokenSource),
	)
}
