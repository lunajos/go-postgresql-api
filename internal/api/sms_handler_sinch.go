package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/raging-racoons/api/internal/config"
	"github.com/raging-racoons/api/internal/models"
	"github.com/raging-racoons/api/internal/repository"
	"github.com/raging-racoons/api/internal/sms/sinch"
)

// SinchSMSHandler handles SMS-related requests using Sinch
type SinchSMSHandler struct {
	logger     *log.Logger
	client     *sinch.Client
	smsConfig  *config.SMSConfig
	defaultFrom string
	smsRepo    *repository.SMSRepository
}

// NewSinchSMSHandler creates a new Sinch SMS handler
func NewSinchSMSHandler(logger *log.Logger, smsConfig *config.SMSConfig, db *sql.DB) (*SinchSMSHandler, error) {
	// Create Sinch client
	client, err := smsConfig.Sinch.CreateSinchClient()
	if err != nil {
		return nil, fmt.Errorf("failed to create Sinch client: %w", err)
	}

	// Determine default from number
	defaultFrom := smsConfig.Sinch.DefaultFrom
	if defaultFrom == "" {
		defaultFrom = smsConfig.DefaultFrom
	}

	// Create SMS repository
	smsRepo := repository.NewSMSRepository(db)

	return &SinchSMSHandler{
		logger:     logger,
		client:     client,
		smsConfig:  smsConfig,
		defaultFrom: defaultFrom,
		smsRepo:    smsRepo,
	}, nil
}

// SMSRequest represents the request body for sending an SMS
type SMSRequest struct {
	To      string `json:"to"`
	From    string `json:"from"`
	Message string `json:"message"`
	Timeout int    `json:"timeout,omitempty"`
}

// SMSResponse represents the response for an SMS request
type SMSResponse struct {
	ID        string    `json:"id"`
	Status    string    `json:"status"`
	To        string    `json:"to"`
	From      string    `json:"from"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
}

// SendSMS handles the send SMS endpoint
func (h *SinchSMSHandler) SendSMS(w http.ResponseWriter, r *http.Request) {
	// Parse request body
	var req SMSRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Printf("Error decoding request body: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate request
	if req.To == "" {
		http.Error(w, "Recipient (to) is required", http.StatusBadRequest)
		return
	}

	if req.Message == "" {
		http.Error(w, "Message is required", http.StatusBadRequest)
		return
	}

	// Use default from if not provided
	from := req.From
	if from == "" {
		from = h.defaultFrom
		if from == "" {
			http.Error(w, "Sender (from) is required", http.StatusBadRequest)
			return
		}
	}

	// Use default timeout if not provided
	timeout := req.Timeout
	if timeout == 0 {
		timeout = h.smsConfig.Sinch.DefaultTimeout
	}

	// Create message
	message := sinch.Message{
		From:    from,
		To:      req.To,
		Body:    req.Message,
		Timeout: timeout,
	}

	// Send SMS
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.SendSMS(ctx, message)
	if err != nil {
		h.logger.Printf("Error sending SMS: %v", err)
		
		// Check for specific error types
		if sinch.IsAuthError(err) {
			http.Error(w, "Authentication failed", http.StatusUnauthorized)
			return
		}
		
		if sinch.IsBadRequestError(err) {
			http.Error(w, "Invalid request: "+err.Error(), http.StatusBadRequest)
			return
		}
		
		if sinch.IsRateLimitError(err) {
			http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
			return
		}
		
		http.Error(w, "Failed to send SMS", http.StatusInternalServerError)
		return
	}

	// Store SMS in database
	smsMessage := &models.SMS{
		ID:      resp.ID,
		To:      resp.To,
		From:    resp.From,
		Message: resp.Body,
		Status:  models.SMSStatusSent,
	}

	if err := h.smsRepo.CreateSMSMessage(ctx, smsMessage); err != nil {
		h.logger.Printf("Error storing SMS in database: %v", err)
		// Continue even if database storage fails
	}

	// Create response
	smsResp := SMSResponse{
		ID:        resp.ID,
		Status:    "sent",
		To:        resp.To,
		From:      resp.From,
		Message:   resp.Body,
		Timestamp: time.Now(),
	}

	// Log the SMS
	h.logger.Printf("SMS sent: ID=%s, To=%s, From=%s",
		smsResp.ID, smsResp.To, smsResp.From)

	// Return response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(smsResp)
}

// SendBulkSMS handles the send bulk SMS endpoint
func (h *SinchSMSHandler) SendBulkSMS(w http.ResponseWriter, r *http.Request) {
	// Parse request body
	var req struct {
		To      []string `json:"to"`
		From    string   `json:"from"`
		Message string   `json:"message"`
		Timeout int      `json:"timeout,omitempty"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Printf("Error decoding request body: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate request
	if len(req.To) == 0 {
		http.Error(w, "Recipients (to) are required", http.StatusBadRequest)
		return
	}

	if req.Message == "" {
		http.Error(w, "Message is required", http.StatusBadRequest)
		return
	}

	// Use default from if not provided
	from := req.From
	if from == "" {
		from = h.defaultFrom
		if from == "" {
			http.Error(w, "Sender (from) is required", http.StatusBadRequest)
			return
		}
	}

	// Use default timeout if not provided
	timeout := req.Timeout
	if timeout == 0 {
		timeout = h.smsConfig.Sinch.DefaultTimeout
	}

	// Create batch request
	batchReq := sinch.SendSMSRequest{
		From:    from,
		To:      req.To,
		Body:    req.Message,
		Timeout: timeout,
	}

	// Send bulk SMS
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()

	resp, err := h.client.SendBatchSMS(ctx, batchReq)
	if err != nil {
		h.logger.Printf("Error sending bulk SMS: %v", err)
		
		// Check for specific error types
		if sinch.IsAuthError(err) {
			http.Error(w, "Authentication failed", http.StatusUnauthorized)
			return
		}
		
		if sinch.IsBadRequestError(err) {
			http.Error(w, "Invalid request: "+err.Error(), http.StatusBadRequest)
			return
		}
		
		if sinch.IsRateLimitError(err) {
			http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
			return
		}
		
		http.Error(w, "Failed to send bulk SMS", http.StatusInternalServerError)
		return
	}

	// Store each SMS in database
	for _, recipient := range req.To {
		smsMessage := &models.SMS{
			ID:      resp.ID + "-" + recipient, // Create unique ID for each recipient
			To:      recipient,
			From:    resp.From,
			Message: resp.Body,
			Status:  models.SMSStatusSent,
			BulkID:  &resp.ID,
		}

		if err := h.smsRepo.CreateSMSMessage(ctx, smsMessage); err != nil {
			h.logger.Printf("Error storing bulk SMS in database for recipient %s: %v", recipient, err)
			// Continue even if database storage fails for some recipients
		}
	}

	// Create response
	bulkResp := struct {
		ID        string    `json:"id"`
		Status    string    `json:"status"`
		To        []string  `json:"to"`
		From      string    `json:"from"`
		Message   string    `json:"message"`
		Timestamp time.Time `json:"timestamp"`
	}{
		ID:        resp.ID,
		Status:    "sent",
		To:        req.To,
		From:      resp.From,
		Message:   resp.Body,
		Timestamp: time.Now(),
	}

	// Log the bulk SMS
	h.logger.Printf("Bulk SMS sent: ID=%s, To=%d recipients, From=%s",
		bulkResp.ID, len(bulkResp.To), bulkResp.From)

	// Return response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(bulkResp)
}

// GetSMSStatus handles the get SMS status endpoint
func (h *SinchSMSHandler) GetSMSStatus(w http.ResponseWriter, r *http.Request) {
	// Get batch ID from URL parameter
	batchID := r.URL.Query().Get("id")
	if batchID == "" {
		http.Error(w, "Batch ID is required", http.StatusBadRequest)
		return
	}

	// First check if we have the SMS in our database
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	sms, err := h.smsRepo.GetSMSByExternalID(ctx, batchID)
	if err != nil {
		h.logger.Printf("Error getting SMS from database: %v", err)
		// Continue to check with Sinch API
	}

	// If found in database, return that status
	if sms != nil {
		smsStatus := models.SMSStatusResponse{
			ID:          sms.ID,
			Status:      sms.Status,
			To:          sms.To,
			From:        sms.From,
			CreatedAt:   sms.CreatedAt,
			UpdatedAt:   sms.UpdatedAt,
			DeliveredAt: sms.DeliveredAt,
			FailedAt:    sms.FailedAt,
			ErrorMessage: sms.ErrorMessage,
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(smsStatus)
		return
	}

	// If not found in database, check with Sinch API
	status, err := h.client.GetSMSStatus(ctx, batchID)
	if err != nil {
		h.logger.Printf("Error getting SMS status from Sinch: %v", err)
		
		// Check for specific error types
		if sinch.IsAuthError(err) {
			http.Error(w, "Authentication failed", http.StatusUnauthorized)
			return
		}
		
		if sinch.IsNotFoundError(err) {
			http.Error(w, "SMS not found", http.StatusNotFound)
			return
		}
		
		http.Error(w, "Failed to get SMS status", http.StatusInternalServerError)
		return
	}

	// Store the status in our database for future reference
	smsMessage := &models.SMS{
		ID:      status.ID,
		Status:  status.Status,
		// Note: SMSStatus from Sinch doesn't include To, From, and Body fields
		// We're only storing the ID and status from the status response
	}

	if err := h.smsRepo.CreateSMSMessage(ctx, smsMessage); err != nil {
		h.logger.Printf("Error storing SMS status in database: %v", err)
		// Continue even if database storage fails
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(status)
}

// TestSendSMS handles the test send SMS endpoint
func (h *SinchSMSHandler) TestSendSMS(w http.ResponseWriter, r *http.Request) {
	// Parse request body
	var req TestSMSRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Printf("Error decoding request body: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate request
	if req.To == "" {
		http.Error(w, "Recipient (to) is required", http.StatusBadRequest)
		return
	}

	if req.Message == "" {
		http.Error(w, "Message is required", http.StatusBadRequest)
		return
	}

	// Use default from if not provided
	from := req.From
	if from == "" {
		from = h.defaultFrom
		if from == "" {
			// For test endpoint, use a default test number
			from = "+123456789"
		}
	}

	// For test endpoint, we'll just simulate a successful response
	// In a real implementation, we could use a sandbox mode or test credentials
	
	// Generate a fake message ID
	messageID := generateMessageID()

	// Create response
	response := TestSMSResponse{
		ID:        messageID,
		Status:    "sent",
		To:        req.To,
		From:      from,
		Message:   req.Message,
		Timestamp: time.Now(),
	}

	// Log the test SMS
	h.logger.Printf("Test SMS sent: ID=%s, To=%s, From=%s, Message=%s",
		response.ID, response.To, response.From, response.Message)

	// Return response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
