package throttle

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/raging-racoons/api/internal/config"
)

// ThrottleConfig holds configuration for the throttler
type ThrottleConfig struct {
	// Maximum messages per second
	MaxMPS int
	// Maximum burst size
	BurstSize int
	// Interval for dynamic rate adjustment
	AdjustmentInterval time.Duration
	// Minimum messages per second
	MinMPS int
	// Maximum messages per second
	MaxAllowedMPS int
}

// DefaultThrottleConfig returns the default throttle configuration
func DefaultThrottleConfig() ThrottleConfig {
	return ThrottleConfig{
		MaxMPS:            100,  // Start with 100 messages per second
		BurstSize:         500,  // Allow bursts of up to 500 messages
		AdjustmentInterval: 1 * time.Minute,
		MinMPS:            10,   // Never go below 10 messages per second
		MaxAllowedMPS:     1000, // Never exceed 1000 messages per second
	}
}

// Throttler manages rate limiting for SMS sending
type Throttler struct {
	config      ThrottleConfig
	logger      *log.Logger
	tokens      int
	lastRefill  time.Time
	mu          sync.Mutex
	successRate float64
	failureRate float64
	adjustCh    chan struct{}
	stopCh      chan struct{}
}

// NewThrottler creates a new throttler
func NewThrottler(config ThrottleConfig, logger *log.Logger) *Throttler {
	t := &Throttler{
		config:     config,
		logger:     logger,
		tokens:     config.BurstSize, // Start with full burst capacity
		lastRefill: time.Now(),
		successRate: 0.95, // Start with 95% success assumption
		failureRate: 0.05,
		adjustCh:    make(chan struct{}, 1),
		stopCh:      make(chan struct{}),
	}

	// Start the token refill goroutine
	go t.refillTokens()
	
	// Start the rate adjustment goroutine
	go t.adjustRates()

	return t
}

// refillTokens periodically refills the token bucket
func (t *Throttler) refillTokens() {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			t.mu.Lock()
			now := time.Now()
			elapsed := now.Sub(t.lastRefill).Seconds()
			t.lastRefill = now

			// Calculate new tokens based on current rate
			newTokens := int(float64(t.config.MaxMPS) * elapsed)
			
			// Add new tokens, but don't exceed burst size
			t.tokens = min(t.tokens+newTokens, t.config.BurstSize)
			t.mu.Unlock()

		case <-t.stopCh:
			return
		}
	}
}

// adjustRates dynamically adjusts the rate based on success/failure
func (t *Throttler) adjustRates() {
	ticker := time.NewTicker(t.config.AdjustmentInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			t.adjustRate()
		case <-t.adjustCh:
			t.adjustRate()
		case <-t.stopCh:
			return
		}
	}
}

// adjustRate adjusts the rate based on success/failure metrics
func (t *Throttler) adjustRate() {
	t.mu.Lock()
	defer t.mu.Unlock()

	// If success rate is high, increase the rate
	if t.successRate > 0.95 {
		// Increase by 10%
		newRate := int(float64(t.config.MaxMPS) * 1.1)
		t.config.MaxMPS = min(newRate, t.config.MaxAllowedMPS)
		t.logger.Printf("Throttle rate increased to %d MPS (success rate: %.2f)", t.config.MaxMPS, t.successRate)
	} else if t.failureRate > 0.10 {
		// If failure rate is high, decrease the rate
		// Decrease by 20%
		newRate := int(float64(t.config.MaxMPS) * 0.8)
		t.config.MaxMPS = max(newRate, t.config.MinMPS)
		t.logger.Printf("Throttle rate decreased to %d MPS (failure rate: %.2f)", t.config.MaxMPS, t.failureRate)
	}
}

// Allow checks if a message can be sent based on current rate limits
func (t *Throttler) Allow() bool {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.tokens > 0 {
		t.tokens--
		return true
	}
	return false
}

// Wait blocks until a token is available or context is canceled
func (t *Throttler) Wait(ctx context.Context) error {
	for {
		if t.Allow() {
			return nil
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(10 * time.Millisecond):
			// Try again after a short delay
		}
	}
}

// ReportSuccess reports a successful message send
func (t *Throttler) ReportSuccess() {
	t.mu.Lock()
	defer t.mu.Unlock()

	// Simple exponential moving average
	t.successRate = 0.9*t.successRate + 0.1
	t.failureRate = 0.9*t.failureRate
	
	// Trigger rate adjustment if needed
	select {
	case t.adjustCh <- struct{}{}:
	default:
		// Channel is full, skip
	}
}

// ReportFailure reports a failed message send
func (t *Throttler) ReportFailure() {
	t.mu.Lock()
	defer t.mu.Unlock()

	// Simple exponential moving average
	t.failureRate = 0.9*t.failureRate + 0.1
	t.successRate = 0.9*t.successRate
	
	// Trigger rate adjustment if needed
	select {
	case t.adjustCh <- struct{}{}:
	default:
		// Channel is full, skip
	}
}

// Stop stops the throttler
func (t *Throttler) Stop() {
	close(t.stopCh)
}

// GetCurrentRate returns the current messages per second rate
func (t *Throttler) GetCurrentRate() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.config.MaxMPS
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// max returns the maximum of two integers
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
