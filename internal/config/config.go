package config

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all configuration for the application
type Config struct {
	Server       ServerConfig
	Database     DatabaseConfig
	Routes       RouteConfig
	Keycloak     KeycloakConfig
	Elasticsearch *ElasticsearchConfig
	APM          *APMConfig
	RunMigrations bool
}

// KeycloakConfig holds the configuration for Keycloak
type KeycloakConfig struct {
	Enabled      bool
	ServerURL    string
	Realm        string
	ClientID     string
	ClientSecret string
}

// ServerConfig holds server-specific configuration
type ServerConfig struct {
	Host         string
	Port         int
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

// DatabaseConfig holds database-specific configuration
type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
}

// Address returns the server address as a string
func (c ServerConfig) Address() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

// ConnectionString returns the database connection string
func (c DatabaseConfig) ConnectionString() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode)
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	// Load .env file if it exists
	_ = godotenv.Load()

	// Load server configuration
	serverConfig := LoadServerConfig()

	// Load database configuration
	databaseConfig := LoadDatabaseConfig()

	// Load routes configuration
	routeConfig := LoadRouteConfig()

	// Load Keycloak configuration
	keycloakConfig := LoadKeycloakConfig()

	// Load Elasticsearch configuration
	elasticsearchConfig, err := LoadElasticsearchConfig()
	if err != nil {
		// Log the error but continue without Elasticsearch
		fmt.Printf("Warning: Failed to load Elasticsearch configuration: %v\n", err)
		elasticsearchConfig = nil
	}

	// Load APM configuration
	var apmConfig *APMConfig
	apmCfg, err := LoadAPMConfig()
	if err != nil {
		// Log the error but continue without APM
		fmt.Printf("Warning: Failed to load APM configuration: %v\n", err)
	} else if apmCfg.Enabled {
		// If APM is enabled, create a pointer to the config
		apmConfig = &apmCfg
	}

	// Determine if migrations should be run
	runMigrations := false
	if val, exists := os.LookupEnv("RUN_MIGRATIONS"); exists {
		runMigrations = val != "false"
	} else {
		runMigrations = true
	}

	// Create and return the config
	return &Config{
		Server:        serverConfig,
		Database:      databaseConfig,
		Routes:        routeConfig,
		Keycloak:      keycloakConfig,
		Elasticsearch: elasticsearchConfig,
		APM:           apmConfig,
		RunMigrations: runMigrations,
	}, nil
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
