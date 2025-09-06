package service

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/raging-racoons/api/internal/config"
	"github.com/raging-racoons/api/internal/models"
	"github.com/raging-racoons/api/internal/queue"
	"github.com/raging-racoons/api/internal/repository"
	"github.com/raging-racoons/api/internal/webhook"
)

// SMSService is the main service for SMS functionality
type SMSService struct {
	DB              *gorm.DB
	SQLDb           *sql.DB
	ValkeyClient    *redis.Client
	SMSRepo         *repository.GormSMSRepository
	SMSQueue        *queue.ValkeySMSQueue
	WebhookProcessor *webhook.WebhookProcessor
	Logger          *log.Logger
	Config          *config.SMSConfig
	ValkeyConfig    *config.ValkeyConfig
	QueueConfig     *config.SMSQueueConfig
}

// NewSMSService creates a new SMS service
func NewSMSService(ctx context.Context, logger *log.Logger) (*SMSService, error) {
	service := &SMSService{
		Logger: logger,
	}

	// Initialize configurations
	if err := service.initConfigs(); err != nil {
		return nil, fmt.Errorf("failed to initialize configurations: %w", err)
	}

	// Initialize database
	if err := service.initDatabase(); err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	// Initialize Valkey client
	if err := service.initValkeyClient(); err != nil {
		return nil, fmt.Errorf("failed to initialize Valkey client: %w", err)
	}

	// Initialize repositories
	service.initRepositories()

	// Initialize webhook processor
	service.initWebhookProcessor()

	// Initialize SMS queue
	service.initSMSQueue(ctx)

	return service, nil
}

// initConfigs initializes all configurations
func (s *SMSService) initConfigs() error {
	// Load SMS configuration
	smsConfig, err := config.LoadSMSConfig()
	if err != nil {
		return fmt.Errorf("failed to load SMS configuration: %w", err)
	}
	s.Config = smsConfig

	// Load Valkey configuration
	valkeyConfig, err := config.LoadValkeyConfig()
	if err != nil {
		return fmt.Errorf("failed to load Valkey configuration: %w", err)
	}
	s.ValkeyConfig = valkeyConfig

	// Load SMS queue configuration
	queueConfig, err := config.LoadSMSQueueConfig()
	if err != nil {
		return fmt.Errorf("failed to load SMS queue configuration: %w", err)
	}
	s.QueueConfig = queueConfig

	return nil
}

// initDatabase initializes the database connection
func (s *SMSService) initDatabase() error {
	// Check if we should skip database initialization (for testing)
	if getEnv("DB_SKIP", "false") == "true" {
		s.Logger.Println("Skipping database initialization for testing")
		return nil
	}

	// Create database connection string
	// Using the standard PostgreSQL connection string format
	host := getEnv("DB_HOST", "localhost")
	user := getEnv("DB_USER", "postgres")
	password := getEnv("DB_PASSWORD", "postgres")
	dbname := getEnv("DB_NAME", "postgres")
	port := getEnv("DB_PORT", "5432")
	
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		host, user, password, dbname, port)

	// Create GORM DB instance
	gormDB, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	s.DB = gormDB

	// Get the underlying SQL DB
	sqlDB, err := gormDB.DB()
	if err != nil {
		return fmt.Errorf("failed to get SQL DB: %w", err)
	}
	s.SQLDb = sqlDB

	// Configure connection pool
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	return nil
}

// initValkeyClient initializes the Valkey client
func (s *SMSService) initValkeyClient() error {
	// Override Valkey config with environment variables
	s.ValkeyConfig.Host = getEnv("VALKEY_HOST", s.ValkeyConfig.Host)
	s.ValkeyConfig.Port = getEnv("VALKEY_PORT", s.ValkeyConfig.Port)
	s.ValkeyConfig.Password = getEnv("VALKEY_PASSWORD", s.ValkeyConfig.Password)
	s.ValkeyConfig.DB = getEnvAsInt("VALKEY_DB", s.ValkeyConfig.DB)

	// Create client
	s.ValkeyClient = s.ValkeyConfig.CreateValkeyClient()

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := s.ValkeyClient.Ping(ctx).Result()
	if err != nil {
		return fmt.Errorf("failed to connect to Valkey: %w", err)
	}

	s.Logger.Printf("Successfully connected to Valkey at %s:%s", s.ValkeyConfig.Host, s.ValkeyConfig.Port)
	return nil
}

// initRepositories initializes all repositories
func (s *SMSService) initRepositories() {
	// Check if database is skipped
	if getEnv("DB_SKIP", "false") == "true" {
		s.Logger.Println("Using mock repository for testing")
		s.SMSRepo = repository.NewMockSMSRepository()
		return
	}

	// Use real repository with database
	s.SMSRepo = repository.NewGormSMSRepository(s.DB)
}

// initWebhookProcessor initializes the webhook processor
func (s *SMSService) initWebhookProcessor() {
	// Skip webhook processor if database is skipped
	if getEnv("DB_SKIP", "false") == "true" {
		s.Logger.Println("Using mock webhook processor for testing")
		s.WebhookProcessor = webhook.NewMockWebhookProcessor(s.Logger)
		return
	}

	// Use real webhook processor
	s.WebhookProcessor = webhook.NewWebhookProcessor(s.SMSRepo, s.Logger)
}

// initSMSQueue initializes the SMS queue
func (s *SMSService) initSMSQueue(ctx context.Context) {
	queueConfig := &queue.ValkeySMSQueueConfig{
		MaxSendRate: s.QueueConfig.MaxSendRate,
		BurstSize:   s.QueueConfig.BurstSize,
		RetryDelay:  s.QueueConfig.RetryDelay,
		MaxRetries:  s.QueueConfig.MaxRetries,
	}
	s.SMSQueue = queue.NewValkeySMSQueue(s.ValkeyClient, s.Logger, queueConfig)

	// Start the burst refill goroutine
	go s.SMSQueue.RefillBurst(ctx)
}

// SendSMS sends an SMS message with throttling and queuing
func (s *SMSService) SendSMS(ctx context.Context, message *models.SMS, priority int) error {
	// Enqueue the message
	return s.SMSQueue.Enqueue(ctx, message, priority)
}

// StartProcessing starts processing SMS messages from the queue
func (s *SMSService) StartProcessing(ctx context.Context, processor func(context.Context, *models.SMS) error) {
	s.SMSQueue.ProcessQueue(ctx, processor)
}

// StartWebhookProcessor starts the webhook processor
func (s *SMSService) StartWebhookProcessor(ctx context.Context) {
	go s.WebhookProcessor.StartProcessor(ctx)
}

// QueueWebhook queues a webhook for delivery
func (s *SMSService) QueueWebhook(ctx context.Context, eventType string, payload interface{}, smsID, deliveryReportID, inboundMessageID *uint) error {
	return s.WebhookProcessor.QueueWebhook(ctx, eventType, payload, smsID, deliveryReportID, inboundMessageID)
}

// Close closes all connections
func (s *SMSService) Close() error {
	// Close SQL DB
	if s.SQLDb != nil {
		if err := s.SQLDb.Close(); err != nil {
			s.Logger.Printf("Error closing SQL DB: %v", err)
		}
	}

	// Close Valkey client
	if s.ValkeyClient != nil {
		if err := s.ValkeyClient.Close(); err != nil {
			s.Logger.Printf("Error closing Valkey client: %v", err)
		}
	}

	return nil
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// getEnvAsInt gets an environment variable as an integer or returns a default value
func getEnvAsInt(key string, defaultValue int) int {
	valueStr := getEnv(key, "")
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}
