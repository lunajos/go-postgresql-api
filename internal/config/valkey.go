package config

import (
	"time"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

// ValkeyConfig holds configuration for Valkey
type ValkeyConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
	PoolSize int
}

// SMSQueueConfig holds configuration for the SMS queue
type SMSQueueConfig struct {
	MaxSendRate int
	BurstSize   int
	RetryDelay  int
	MaxRetries  int
}

// LoadValkeyConfig loads Valkey configuration from environment variables
func LoadValkeyConfig() (*ValkeyConfig, error) {
	// Load .env file if it exists
	_ = godotenv.Load()

	config := &ValkeyConfig{
		Host:     getEnv("VALKEY_HOST", "localhost"),
		Port:     getEnv("VALKEY_PORT", "6379"),
		Password: getEnv("VALKEY_PASSWORD", ""),
		DB:       getEnvAsInt("VALKEY_DB", 0),
		PoolSize: getEnvAsInt("VALKEY_POOL_SIZE", 10),
	}

	return config, nil
}

// LoadSMSQueueConfig loads SMS queue configuration from environment variables
func LoadSMSQueueConfig() (*SMSQueueConfig, error) {
	// Load .env file if it exists
	_ = godotenv.Load()

	config := &SMSQueueConfig{
		MaxSendRate: getEnvAsInt("SMS_MAX_SEND_RATE", 100),
		BurstSize:   getEnvAsInt("SMS_BURST_SIZE", 500),
		RetryDelay:  getEnvAsInt("SMS_RETRY_DELAY", 60),
		MaxRetries:  getEnvAsInt("SMS_MAX_RETRIES", 3),
	}

	return config, nil
}

// CreateValkeyClient creates a new Valkey client
func (c *ValkeyConfig) CreateValkeyClient() *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:         c.Host + ":" + c.Port,
		Password:     c.Password,
		DB:           c.DB,
		PoolSize:     c.PoolSize,
		MinIdleConns: 5,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolTimeout:  4 * time.Second,
	})
}
