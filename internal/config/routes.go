package config

// RouteConfig holds the configuration for API routes
type RouteConfig struct {
	// Base paths for different API groups
	HealthPath    string // Path for health endpoint
	ApiV1Path     string // Base path for API v1 endpoints
	MessageApiV1Path string // Base path for Message API v1 endpoints
	WebhookPath   string // Base path for webhook endpoints
	SwaggerPath   string // Base path for Swagger documentation
}

// DefaultRouteConfig returns the default route configuration
func DefaultRouteConfig() RouteConfig {
	return RouteConfig{
		HealthPath:    "/health",
		ApiV1Path:     "/api/v1",
		MessageApiV1Path: "/message-api/v1",
		WebhookPath:   "/webhook",
		SwaggerPath:   "/swagger",
	}
}

// LoadRouteConfig loads route configuration from environment variables
func LoadRouteConfig() RouteConfig {
	// Start with default configuration
	cfg := DefaultRouteConfig()

	// Override with environment variables if provided
	if path := getEnv("ROUTE_HEALTH_PATH", ""); path != "" {
		cfg.HealthPath = path
	}
	if path := getEnv("ROUTE_API_V1_PATH", ""); path != "" {
		cfg.ApiV1Path = path
	}
	if path := getEnv("ROUTE_MESSAGE_API_V1_PATH", ""); path != "" {
		cfg.MessageApiV1Path = path
	}
	if path := getEnv("ROUTE_WEBHOOK_PATH", ""); path != "" {
		cfg.WebhookPath = path
	}
	if path := getEnv("ROUTE_SWAGGER_PATH", ""); path != "" {
		cfg.SwaggerPath = path
	}

	return cfg
}
