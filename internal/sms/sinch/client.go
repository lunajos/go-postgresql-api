package sinch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/raging-racoons/api/internal/httpx"
)

// Client is a client for the Sinch SMS API
type Client struct {
	httpClient  *http.Client
	baseURL     *url.URL
	tokenSource TokenSource
	region      Region
}

// ClientOption is a function that configures a Client
type ClientOption func(*Client) error

// WithRegion sets the region for the client
func WithRegion(region Region) ClientOption {
	return func(c *Client) error {
		baseURL, err := GetBaseURL(region)
		if err != nil {
			return err
		}
		c.baseURL = baseURL
		c.region = region
		return nil
	}
}

// WithHTTPClient sets the HTTP client for the client
func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(c *Client) error {
		c.httpClient = httpClient
		return nil
	}
}

// WithTokenSource sets the token source for the client
func WithTokenSource(tokenSource TokenSource) ClientOption {
	return func(c *Client) error {
		c.tokenSource = tokenSource
		return nil
	}
}

// NewClient creates a new Sinch SMS client
func NewClient(options ...ClientOption) (*Client, error) {
	// Create client with default values
	client := &Client{
		httpClient: httpx.NewClient(httpx.DefaultClientConfig()),
		region:     DefaultRegion,
	}

	// Apply options
	for _, option := range options {
		if err := option(client); err != nil {
			return nil, err
		}
	}

	// Set default base URL if not set
	if client.baseURL == nil {
		baseURL, err := GetBaseURL(client.region)
		if err != nil {
			return nil, err
		}
		client.baseURL = baseURL
	}

	// Ensure token source is set
	if client.tokenSource == nil {
		return nil, fmt.Errorf("token source is required")
	}

	return client, nil
}

// Message represents an SMS message
type Message struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Body    string `json:"body"`
	Timeout int    `json:"timeout,omitempty"`
}

// SendSMSRequest represents a request to send an SMS
type SendSMSRequest struct {
	From    string   `json:"from"`
	To      []string `json:"to"`
	Body    string   `json:"body"`
	Timeout int      `json:"timeout,omitempty"`
}

// SendSMSResponse represents a response from sending an SMS
type SendSMSResponse struct {
	ID      string `json:"id"`
	To      string `json:"to"`
	From    string `json:"from"`
	Body    string `json:"body"`
	Type    string `json:"type"`
	Created string `json:"created"`
}

// BatchSMSResponse represents a response from sending a batch of SMS
type BatchSMSResponse struct {
	ID      string `json:"id"`
	To      string `json:"to"`
	From    string `json:"from"`
	Body    string `json:"body"`
	Type    string `json:"type"`
	Created string `json:"created"`
}

// SMSStatus represents the status of an SMS
type SMSStatus struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Code   int    `json:"code"`
}

// SendSMS sends a single SMS message
func (c *Client) SendSMS(ctx context.Context, message Message) (*SendSMSResponse, error) {
	// Create request body
	reqBody := SendSMSRequest{
		From:    message.From,
		To:      []string{message.To},
		Body:    message.Body,
		Timeout: message.Timeout,
	}

	// Marshal request body
	reqBodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request body: %w", err)
	}

	// Create request
	endpoint := GetSendSMSEndpoint(c.baseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.URL(), bytes.NewReader(reqBodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")

	// Add authentication
	if err := c.tokenSource.AddAuthToRequest(req); err != nil {
		return nil, fmt.Errorf("failed to add authentication: %w", err)
	}

	// Send request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Check for errors
	if err := ParseErrorResponse(resp); err != nil {
		return nil, err
	}

	// Parse response
	var smsResp SendSMSResponse
	if err := json.NewDecoder(resp.Body).Decode(&smsResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &smsResp, nil
}

// SendBatchSMS sends multiple SMS messages in a batch
func (c *Client) SendBatchSMS(ctx context.Context, request SendSMSRequest) (*BatchSMSResponse, error) {
	// Marshal request body
	reqBodyBytes, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request body: %w", err)
	}

	// Create request
	endpoint := GetBatchSMSEndpoint(c.baseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.URL(), bytes.NewReader(reqBodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")

	// Add authentication
	if err := c.tokenSource.AddAuthToRequest(req); err != nil {
		return nil, fmt.Errorf("failed to add authentication: %w", err)
	}

	// Send request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Check for errors
	if err := ParseErrorResponse(resp); err != nil {
		return nil, err
	}

	// Parse response
	var batchResp BatchSMSResponse
	if err := json.NewDecoder(resp.Body).Decode(&batchResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &batchResp, nil
}

// GetSMSStatus gets the status of an SMS message
func (c *Client) GetSMSStatus(ctx context.Context, batchID string) (*SMSStatus, error) {
	// Create request
	endpoint := GetSMSStatusEndpoint(c.baseURL, batchID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.URL(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add authentication
	if err := c.tokenSource.AddAuthToRequest(req); err != nil {
		return nil, fmt.Errorf("failed to add authentication: %w", err)
	}

	// Send request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Check for errors
	if err := ParseErrorResponse(resp); err != nil {
		return nil, err
	}

	// Parse response
	var status SMSStatus
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &status, nil
}

// DeliveryReport represents a delivery report for an SMS
type DeliveryReport struct {
	BatchID     string    `json:"batch_id"`
	Recipient   string    `json:"recipient"`
	Status      string    `json:"status"`
	StatusCode  int       `json:"status_code"`
	StatusDesc  string    `json:"status_desc"`
	Timestamp   time.Time `json:"timestamp"`
	ApplyedTos  []string  `json:"applyed_tos,omitempty"`
	Operator    string    `json:"operator,omitempty"`
	OperatorID  string    `json:"operator_id,omitempty"`
	CountryCode string    `json:"country_code,omitempty"`
}

// GetDeliveryReport gets the delivery report for an SMS
func (c *Client) GetDeliveryReport(ctx context.Context, batchID string) ([]*DeliveryReport, error) {
	// Create request
	endpoint := GetDeliveryReportEndpoint(c.baseURL, batchID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.URL(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add authentication
	if err := c.tokenSource.AddAuthToRequest(req); err != nil {
		return nil, fmt.Errorf("failed to add authentication: %w", err)
	}

	// Send request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Check for errors
	if err := ParseErrorResponse(resp); err != nil {
		return nil, err
	}

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Parse response
	var reports []*DeliveryReport
	if err := json.Unmarshal(body, &reports); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return reports, nil
}

// InboundMessage represents an inbound SMS message
type InboundMessage struct {
	ID        string    `json:"id"`
	From      string    `json:"from"`
	To        string    `json:"to"`
	Body      string    `json:"body"`
	Timestamp time.Time `json:"timestamp"`
}

// GetInboundMessages gets inbound SMS messages
func (c *Client) GetInboundMessages(ctx context.Context) ([]*InboundMessage, error) {
	// Create request
	endpoint := GetInboundEndpoint(c.baseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.URL(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add authentication
	if err := c.tokenSource.AddAuthToRequest(req); err != nil {
		return nil, fmt.Errorf("failed to add authentication: %w", err)
	}

	// Send request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Check for errors
	if err := ParseErrorResponse(resp); err != nil {
		return nil, err
	}

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Parse response
	var messages []*InboundMessage
	if err := json.Unmarshal(body, &messages); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return messages, nil
}
