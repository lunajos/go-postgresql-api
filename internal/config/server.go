package config

import (
	"strconv"
	"time"
)

// LoadServerConfig loads server configuration from environment variables
func LoadServerConfig() ServerConfig {
	// Parse server port
	port, err := strconv.Atoi(getEnv("SERVER_PORT", "9999"))
	if err != nil {
		// Default to 9999 if parsing fails
		port = 9999
	}

	// Parse timeouts
	readTimeout, err := time.ParseDuration(getEnv("SERVER_READ_TIMEOUT", "5s"))
	if err != nil {
		readTimeout = 5 * time.Second
	}

	writeTimeout, err := time.ParseDuration(getEnv("SERVER_WRITE_TIMEOUT", "10s"))
	if err != nil {
		writeTimeout = 10 * time.Second
	}

	idleTimeout, err := time.ParseDuration(getEnv("SERVER_IDLE_TIMEOUT", "120s"))
	if err != nil {
		idleTimeout = 120 * time.Second
	}

	return ServerConfig{
		Host:         getEnv("SERVER_HOST", "0.0.0.0"),
		Port:         port,
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
		IdleTimeout:  idleTimeout,
	}
}

// LoadKeycloakConfig loads Keycloak configuration from environment variables
func LoadKeycloakConfig() KeycloakConfig {
	enabled := getEnv("KEYCLOAK_ENABLED", "false") == "true"

	return KeycloakConfig{
		Enabled:      enabled,
		ServerURL:    getEnv("KEYCLOAK_SERVER_URL", "http://localhost:8080"),
		Realm:        getEnv("KEYCLOAK_REALM", "raging-racoons"),
		ClientID:     getEnv("KEYCLOAK_CLIENT_ID", "api-client"),
		ClientSecret: getEnv("KEYCLOAK_CLIENT_SECRET", ""),
	}
}
