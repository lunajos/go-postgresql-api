package observability

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"sync"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
	"github.com/raging-racoons/api/internal/config"
	"github.com/redis/go-redis/v9"
)

// MetricsCollector collects and sends metrics to Elasticsearch
type MetricsCollector struct {
	esClient      *elasticsearch.Client
	index         string
	serviceName   string
	hostname      string
	batchSize     int
	flushInterval time.Duration
	logger        *Logger
	
	// Database connections for metrics collection
	db        *sql.DB
	redisClient *redis.Client
	
	// Buffered metrics
	buffer     []map[string]interface{}
	bufferLock sync.Mutex
	
	// Context for shutdown
	ctx        context.Context
	cancelFunc context.CancelFunc
}

// NewMetricsCollector creates a new metrics collector
func NewMetricsCollector(cfg *config.ElasticsearchConfig, serviceName string, logger *Logger, db *sql.DB, redisClient *redis.Client) (*MetricsCollector, error) {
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
	
	// Create context for shutdown
	ctx, cancel := context.WithCancel(context.Background())
	
	// Create metrics collector
	collector := &MetricsCollector{
		esClient:      esClient,
		index:         cfg.MetricsIndex,
		serviceName:   serviceName,
		hostname:      hostname,
		batchSize:     cfg.BatchSize,
		flushInterval: cfg.FlushInterval,
		logger:        logger,
		db:            db,
		redisClient:   redisClient,
		buffer:        make([]map[string]interface{}, 0, cfg.BatchSize),
		ctx:           ctx,
		cancelFunc:    cancel,
	}
	
	// Start background flusher
	go collector.backgroundFlusher()
	
	// Create index template
	if err := collector.CreateIndexTemplate(); err != nil {
		logger.Warn("Failed to create metrics index template", map[string]interface{}{
			"error": err.Error(),
		})
	}
	
	return collector, nil
}

// backgroundFlusher periodically flushes metrics to Elasticsearch
func (c *MetricsCollector) backgroundFlusher() {
	ticker := time.NewTicker(c.flushInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			if err := c.Flush(); err != nil {
				c.logger.Error("Failed to flush metrics", map[string]interface{}{
					"error": err.Error(),
				})
			}
		case <-c.ctx.Done():
			// Flush remaining metrics before exiting
			if err := c.Flush(); err != nil {
				c.logger.Error("Failed to flush metrics during shutdown", map[string]interface{}{
					"error": err.Error(),
				})
			}
			return
		}
	}
}

// Close flushes any remaining metrics and stops the background flusher
func (c *MetricsCollector) Close() error {
	c.cancelFunc()
	return nil
}

// Flush sends buffered metrics to Elasticsearch
func (c *MetricsCollector) Flush() error {
	c.bufferLock.Lock()
	defer c.bufferLock.Unlock()
	
	if len(c.buffer) == 0 {
		return nil
	}
	
	var buf bytes.Buffer
	
	// Build the bulk request
	for _, doc := range c.buffer {
		// Add metadata for the Elasticsearch bulk API
		meta := map[string]interface{}{
			"index": map[string]interface{}{
				"_index": c.index,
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
	res, err := c.esClient.Bulk(bytes.NewReader(buf.Bytes()))
	if err != nil {
		return fmt.Errorf("failed to send metrics to Elasticsearch: %w", err)
	}
	defer res.Body.Close()
	
	// Check for errors
	if res.IsError() {
		return fmt.Errorf("Elasticsearch bulk API returned error: %s", res.String())
	}
	
	// Clear buffer
	c.buffer = c.buffer[:0]
	
	return nil
}

// RecordMetric records a metric
func (c *MetricsCollector) RecordMetric(metricType string, name string, value interface{}, tags map[string]interface{}) {
	// Create metric entry
	entry := map[string]interface{}{
		"@timestamp":   time.Now().UTC().Format(time.RFC3339Nano),
		"metric.type":  metricType,
		"metric.name":  name,
		"metric.value": value,
		"service.name": c.serviceName,
		"host.name":    c.hostname,
	}
	
	// Add additional tags
	for k, v := range tags {
		entry[k] = v
	}
	
	// Add to buffer
	c.bufferLock.Lock()
	defer c.bufferLock.Unlock()
	
	c.buffer = append(c.buffer, entry)
	
	// Flush if buffer is full
	if len(c.buffer) >= c.batchSize {
		if err := c.Flush(); err != nil {
			c.logger.Error("Failed to flush metrics", map[string]interface{}{
				"error": err.Error(),
			})
		}
	}
}

// CollectSystemMetrics collects system metrics
func (c *MetricsCollector) CollectSystemMetrics() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	
	// Record memory metrics
	c.RecordMetric("gauge", "memory.alloc", m.Alloc, nil)
	c.RecordMetric("gauge", "memory.total_alloc", m.TotalAlloc, nil)
	c.RecordMetric("gauge", "memory.sys", m.Sys, nil)
	c.RecordMetric("gauge", "memory.heap_alloc", m.HeapAlloc, nil)
	c.RecordMetric("gauge", "memory.heap_sys", m.HeapSys, nil)
	c.RecordMetric("gauge", "memory.heap_idle", m.HeapIdle, nil)
	c.RecordMetric("gauge", "memory.heap_inuse", m.HeapInuse, nil)
	c.RecordMetric("gauge", "memory.heap_released", m.HeapReleased, nil)
	c.RecordMetric("gauge", "memory.heap_objects", m.HeapObjects, nil)
	c.RecordMetric("gauge", "memory.stack_inuse", m.StackInuse, nil)
	c.RecordMetric("gauge", "memory.stack_sys", m.StackSys, nil)
	c.RecordMetric("gauge", "memory.mspan_inuse", m.MSpanInuse, nil)
	c.RecordMetric("gauge", "memory.mspan_sys", m.MSpanSys, nil)
	c.RecordMetric("gauge", "memory.mcache_inuse", m.MCacheInuse, nil)
	c.RecordMetric("gauge", "memory.mcache_sys", m.MCacheSys, nil)
	c.RecordMetric("gauge", "memory.gc_sys", m.GCSys, nil)
	c.RecordMetric("gauge", "memory.other_sys", m.OtherSys, nil)
	c.RecordMetric("gauge", "memory.next_gc", m.NextGC, nil)
	c.RecordMetric("gauge", "memory.last_gc", m.LastGC, nil)
	c.RecordMetric("gauge", "memory.gc_cpu_fraction", m.GCCPUFraction, nil)
	c.RecordMetric("gauge", "memory.num_gc", m.NumGC, nil)
	c.RecordMetric("gauge", "memory.num_forced_gc", m.NumForcedGC, nil)
	
	// Record goroutine count
	c.RecordMetric("gauge", "goroutines", runtime.NumGoroutine(), nil)
}

// CollectPostgresMetrics collects PostgreSQL metrics from the application's perspective
func (c *MetricsCollector) CollectPostgresMetrics() {
	if c.db == nil {
		return
	}
	
	// Collect connection stats - these are application-side metrics
	stats := c.db.Stats()
	c.RecordMetric("gauge", "postgres.connections.open", stats.OpenConnections, nil)
	c.RecordMetric("gauge", "postgres.connections.in_use", stats.InUse, nil)
	c.RecordMetric("gauge", "postgres.connections.idle", stats.Idle, nil)
	c.RecordMetric("gauge", "postgres.connections.wait_count", stats.WaitCount, nil)
	c.RecordMetric("gauge", "postgres.connections.wait_duration", stats.WaitDuration.Milliseconds(), nil)
	c.RecordMetric("gauge", "postgres.connections.max_idle_closed", stats.MaxIdleClosed, nil)
	c.RecordMetric("gauge", "postgres.connections.max_lifetime_closed", stats.MaxLifetimeClosed, nil)
}

// CollectValkeyMetrics collects Valkey/Redis metrics
func (c *MetricsCollector) CollectValkeyMetrics() {
	if c.redisClient == nil {
		return
	}
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	// Get Redis info
	info, err := c.redisClient.Info(ctx).Result()
	if err != nil {
		c.logger.Error("Failed to collect Valkey metrics", map[string]interface{}{
			"error": err.Error(),
		})
		return
	}
	
	// Parse info
	sections := parseRedisInfo(info)
	
	// Record server metrics
	if server, ok := sections["Server"]; ok {
		if uptime, ok := server["uptime_in_seconds"]; ok {
			if val, err := parseInt64(uptime); err == nil {
				c.RecordMetric("gauge", "valkey.uptime", val, nil)
			}
		}
		
		if connectedClients, ok := server["connected_clients"]; ok {
			if val, err := parseInt64(connectedClients); err == nil {
				c.RecordMetric("gauge", "valkey.connected_clients", val, nil)
			}
		}
	}
	
	// Record memory metrics
	if memory, ok := sections["Memory"]; ok {
		if usedMemory, ok := memory["used_memory"]; ok {
			if val, err := parseInt64(usedMemory); err == nil {
				c.RecordMetric("gauge", "valkey.memory.used", val, nil)
			}
		}
		
		if usedMemoryRss, ok := memory["used_memory_rss"]; ok {
			if val, err := parseInt64(usedMemoryRss); err == nil {
				c.RecordMetric("gauge", "valkey.memory.rss", val, nil)
			}
		}
		
		if memFragmentationRatio, ok := memory["mem_fragmentation_ratio"]; ok {
			if val, err := parseFloat64(memFragmentationRatio); err == nil {
				c.RecordMetric("gauge", "valkey.memory.fragmentation_ratio", val, nil)
			}
		}
	}
	
	// Record stats metrics
	if stats, ok := sections["Stats"]; ok {
		if totalConnections, ok := stats["total_connections_received"]; ok {
			if val, err := parseInt64(totalConnections); err == nil {
				c.RecordMetric("counter", "valkey.connections.total", val, nil)
			}
		}
		
		if totalCommands, ok := stats["total_commands_processed"]; ok {
			if val, err := parseInt64(totalCommands); err == nil {
				c.RecordMetric("counter", "valkey.commands.total", val, nil)
			}
		}
		
		if keyspaceHits, ok := stats["keyspace_hits"]; ok {
			if val, err := parseInt64(keyspaceHits); err == nil {
				c.RecordMetric("counter", "valkey.keyspace.hits", val, nil)
			}
		}
		
		if keyspaceMisses, ok := stats["keyspace_misses"]; ok {
			if val, err := parseInt64(keyspaceMisses); err == nil {
				c.RecordMetric("counter", "valkey.keyspace.misses", val, nil)
			}
		}
	}
	
	// Record keyspace metrics
	for section, values := range sections {
		if len(section) >= 2 && section[:2] == "db" {
			if keys, ok := values["keys"]; ok {
				if val, err := parseInt64(keys); err == nil {
					c.RecordMetric("gauge", "valkey.keyspace.keys", val, map[string]interface{}{
						"db": section,
					})
				}
			}
			
			if expires, ok := values["expires"]; ok {
				if val, err := parseInt64(expires); err == nil {
					c.RecordMetric("gauge", "valkey.keyspace.expires", val, map[string]interface{}{
						"db": section,
					})
				}
			}
		}
	}
	
	// Get queue metrics
	queueStats, err := c.redisClient.HGetAll(ctx, "sms:queue:stats").Result()
	if err == nil {
		for key, value := range queueStats {
			if val, err := parseInt64(value); err == nil {
				c.RecordMetric("gauge", "valkey.queue."+key, val, map[string]interface{}{
					"queue": "sms",
				})
			}
		}
	}
}

// StartMetricsCollection starts collecting metrics at regular intervals
func (c *MetricsCollector) StartMetricsCollection(interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()
		
		for {
			select {
			case <-ticker.C:
				c.CollectSystemMetrics()
				c.CollectPostgresMetrics()
				c.CollectValkeyMetrics()
			case <-c.ctx.Done():
				return
			}
		}
	}()
}

// CreateIndexTemplate creates an index template for metrics
func (c *MetricsCollector) CreateIndexTemplate() error {
	// Define the index template
	template := map[string]interface{}{
		"index_patterns": []string{c.index + "*"},
		"settings": map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 0,
		},
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"type": "date",
				},
				"metric.type": map[string]interface{}{
					"type": "keyword",
				},
				"metric.name": map[string]interface{}{
					"type": "keyword",
				},
				"metric.value": map[string]interface{}{
					"type": "float",
				},
				"service.name": map[string]interface{}{
					"type": "keyword",
				},
				"host.name": map[string]interface{}{
					"type": "keyword",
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
		Name: c.index + "-template",
		Body: bytes.NewReader(body),
	}
	
	res, err := req.Do(context.Background(), c.esClient)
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

// Helper functions for parsing Redis info

// parseRedisInfo parses Redis INFO command output into a map of sections
func parseRedisInfo(info string) map[string]map[string]string {
	result := make(map[string]map[string]string)
	var currentSection string
	
	for _, line := range bytes.Split([]byte(info), []byte("\n")) {
		if len(line) == 0 || line[0] == '#' {
			continue
		}
		
		if line[0] == '[' && line[len(line)-1] == ']' {
			currentSection = string(line[1 : len(line)-1])
			result[currentSection] = make(map[string]string)
			continue
		}
		
		parts := bytes.SplitN(line, []byte(":"), 2)
		if len(parts) != 2 || len(currentSection) == 0 {
			continue
		}
		
		key := string(parts[0])
		value := string(parts[1])
		result[currentSection][key] = value
	}
	
	return result
}

// parseInt64 parses a string to int64
func parseInt64(s string) (int64, error) {
	var result int64
	_, err := fmt.Sscanf(s, "%d", &result)
	return result, err
}

// parseFloat64 parses a string to float64
func parseFloat64(s string) (float64, error) {
	var result float64
	_, err := fmt.Sscanf(s, "%f", &result)
	return result, err
}
