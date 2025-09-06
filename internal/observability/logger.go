package observability

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
	"github.com/raging-racoons/api/internal/config"
)

// LogLevel represents the severity of a log message
type LogLevel int

const (
	// Log levels
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
	FATAL
)

// String returns the string representation of the log level
func (l LogLevel) String() string {
	switch l {
	case DEBUG:
		return "debug"
	case INFO:
		return "info"
	case WARN:
		return "warn"
	case ERROR:
		return "error"
	case FATAL:
		return "fatal"
	default:
		return "unknown"
	}
}

// Logger is a structured logger that sends logs to Elasticsearch
type Logger struct {
	esClient       *elasticsearch.Client
	index          string
	serviceName    string
	hostname       string
	batchSize      int
	flushInterval  time.Duration
	logLevel       LogLevel
	fallbackLogger *log.Logger
	
	// Buffered logs
	buffer     []map[string]interface{}
	bufferLock sync.Mutex
	
	// Context for shutdown
	ctx        context.Context
	cancelFunc context.CancelFunc
}

// NewLogger creates a new Elasticsearch logger
func NewLogger(cfg *config.ElasticsearchConfig, serviceName string) (*Logger, error) {
	// Create Elasticsearch client
	esCfg := elasticsearch.Config{
		Addresses: []string{cfg.Address()},
		Username:  cfg.Username,
		Password:  cfg.Password,
	}
	
	esClient, err := elasticsearch.NewClient(esCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create Elasticsearch client: %w", err)
	}
	
	// Get hostname
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}
	
	// Parse log level
	var logLevel LogLevel
	switch strings.ToLower(cfg.LogLevel) {
	case "debug":
		logLevel = DEBUG
	case "info":
		logLevel = INFO
	case "warn":
		logLevel = WARN
	case "error":
		logLevel = ERROR
	case "fatal":
		logLevel = FATAL
	default:
		logLevel = INFO
	}
	
	// Create context for shutdown
	ctx, cancel := context.WithCancel(context.Background())
	
	// Create logger
	logger := &Logger{
		esClient:       esClient,
		index:          cfg.LogsIndex,
		serviceName:    serviceName,
		hostname:       hostname,
		batchSize:      cfg.BatchSize,
		flushInterval:  cfg.FlushInterval,
		logLevel:       logLevel,
		fallbackLogger: log.New(os.Stdout, "["+serviceName+"] ", log.LstdFlags),
		buffer:         make([]map[string]interface{}, 0, cfg.BatchSize),
		ctx:            ctx,
		cancelFunc:     cancel,
	}
	
	// Start background flusher
	go logger.backgroundFlusher()
	
	return logger, nil
}

// backgroundFlusher periodically flushes logs to Elasticsearch
func (l *Logger) backgroundFlusher() {
	ticker := time.NewTicker(l.flushInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			if err := l.Flush(); err != nil {
				l.fallbackLogger.Printf("Failed to flush logs: %v", err)
			}
		case <-l.ctx.Done():
			// Flush remaining logs before exiting
			if err := l.Flush(); err != nil {
				l.fallbackLogger.Printf("Failed to flush logs during shutdown: %v", err)
			}
			return
		}
	}
}

// Close flushes any remaining logs and stops the background flusher
func (l *Logger) Close() error {
	l.cancelFunc()
	return nil
}

// Flush sends buffered logs to Elasticsearch
func (l *Logger) Flush() error {
	l.bufferLock.Lock()
	defer l.bufferLock.Unlock()
	
	if len(l.buffer) == 0 {
		return nil
	}
	
	var buf bytes.Buffer
	
	// Build the bulk request
	for _, doc := range l.buffer {
		// Add metadata for the Elasticsearch bulk API
		meta := map[string]interface{}{
			"index": map[string]interface{}{
				"_index": l.index,
			},
		}
		
		// Marshal metadata
		if err := json.NewEncoder(&buf).Encode(meta); err != nil {
			return fmt.Errorf("failed to encode metadata: %w", err)
		}
		
		// Marshal document
		if err := json.NewEncoder(&buf).Encode(doc); err != nil {
			return fmt.Errorf("failed to encode document: %w", err)
		}
	}
	
	// Send to Elasticsearch
	res, err := l.esClient.Bulk(bytes.NewReader(buf.Bytes()))
	if err != nil {
		// Log to fallback logger and return error
		l.fallbackLogger.Printf("Failed to send logs to Elasticsearch: %v", err)
		return fmt.Errorf("failed to send logs to Elasticsearch: %w", err)
	}
	defer res.Body.Close()
	
	// Check for errors
	if res.IsError() {
		l.fallbackLogger.Printf("Elasticsearch bulk API returned error: %s", res.String())
		return fmt.Errorf("Elasticsearch bulk API returned error: %s", res.String())
	}
	
	// Clear buffer
	l.buffer = l.buffer[:0]
	
	return nil
}

// log adds a log entry to the buffer
func (l *Logger) log(level LogLevel, message string, fields map[string]interface{}) {
	// Skip logging if level is below configured level
	if level < l.logLevel {
		return
	}
	
	// Get caller information
	_, file, line, ok := runtime.Caller(2)
	if !ok {
		file = "unknown"
		line = 0
	}
	
	// Create log entry
	entry := map[string]interface{}{
		"@timestamp":   time.Now().UTC().Format(time.RFC3339Nano),
		"message":      message,
		"level":        level.String(),
		"service.name": l.serviceName,
		"host.name":    l.hostname,
		"file.path":    file,
		"file.line":    line,
	}
	
	// Add additional fields
	for k, v := range fields {
		entry[k] = v
	}
	
	// Add to buffer
	l.bufferLock.Lock()
	defer l.bufferLock.Unlock()
	
	l.buffer = append(l.buffer, entry)
	
	// Also log to fallback logger
	l.fallbackLogger.Printf("[%s] %s", strings.ToUpper(level.String()), message)
	
	// Flush if buffer is full
	if len(l.buffer) >= l.batchSize {
		if err := l.Flush(); err != nil {
			l.fallbackLogger.Printf("Failed to flush logs: %v", err)
		}
	}
}

// Debug logs a debug message
func (l *Logger) Debug(message string, fields map[string]interface{}) {
	l.log(DEBUG, message, fields)
}

// Info logs an info message
func (l *Logger) Info(message string, fields map[string]interface{}) {
	l.log(INFO, message, fields)
}

// Warn logs a warning message
func (l *Logger) Warn(message string, fields map[string]interface{}) {
	l.log(WARN, message, fields)
}

// Error logs an error message
func (l *Logger) Error(message string, fields map[string]interface{}) {
	l.log(ERROR, message, fields)
}

// Fatal logs a fatal message and exits the program
func (l *Logger) Fatal(message string, fields map[string]interface{}) {
	l.log(FATAL, message, fields)
	os.Exit(1)
}

// CreateIndexTemplate creates an index template for logs
func (l *Logger) CreateIndexTemplate() error {
	// Define the index template
	template := map[string]interface{}{
		"index_patterns": []string{l.index + "*"},
		"settings": map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 0,
		},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"type": "date",
				},
				"message": map[string]interface{}{
					"type": "text",
				},
				"level": map[string]interface{}{
					"type": "keyword",
				},
				"service.name": map[string]interface{}{
					"type": "keyword",
				},
				"host.name": map[string]interface{}{
					"type": "keyword",
				},
				"file.path": map[string]interface{}{
					"type": "keyword",
				},
				"file.line": map[string]interface{}{
					"type": "integer",
				},
			},
		},
	}
	
	// Convert template to JSON
	body, err := json.Marshal(template)
	if err != nil {
		return fmt.Errorf("failed to marshal template: %w", err)
	}
	
	// Create index template
	req := esapi.IndicesPutTemplateRequest{
		Name: l.index + "-template",
		Body: bytes.NewReader(body),
	}
	
	res, err := req.Do(context.Background(), l.esClient)
	if err != nil {
		return fmt.Errorf("failed to create index template: %w", err)
	}
	defer res.Body.Close()
	
	// Check for errors
	if res.IsError() {
		return fmt.Errorf("failed to create index template: %s", res.String())
	}
	
	return nil
}
