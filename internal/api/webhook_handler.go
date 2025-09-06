package api

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/raging-racoons/api/internal/models"
	"github.com/raging-racoons/api/internal/repository"
)

// WebhookHandler handles webhook callbacks from SMS providers
type WebhookHandler struct {
	logger  *log.Logger
	smsRepo *repository.SMSRepository
}

// NewWebhookHandler creates a new webhook handler
func NewWebhookHandler(logger *log.Logger, smsRepo *repository.SMSRepository) *WebhookHandler {
	return &WebhookHandler{
		logger:  logger,
		smsRepo: smsRepo,
	}
}

// HandleSinchDeliveryReport handles delivery reports from Sinch
func (h *WebhookHandler) HandleSinchDeliveryReport(w http.ResponseWriter, r *http.Request) {
	// Read and parse the request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Printf("Error reading webhook body: %v", err)
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}

	// Parse the delivery report
	var report models.DeliveryStatusWebhookPayload
	if err := json.Unmarshal(body, &report); err != nil {
		h.logger.Printf("Error parsing delivery report: %v", err)
		http.Error(w, "Invalid delivery report format", http.StatusBadRequest)
		return
	}

	// Validate the report
	if report.ID == "" {
		http.Error(w, "Message ID is required", http.StatusBadRequest)
		return
	}

	if report.Status == "" {
		http.Error(w, "Status is required", http.StatusBadRequest)
		return
	}

	// Create context with timeout
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	// Update the SMS status in the database
	var errorMessage *string
	if report.ErrorMessage != nil {
		errorMessage = report.ErrorMessage
	}

	var errorCode *string
	if report.ErrorCode != nil {
		errorCode = report.ErrorCode
	}

	// Store the delivery report
	err = h.smsRepo.CreateDeliveryReport(ctx, report.ID, report.Status, errorCode, errorMessage)
	if err != nil {
		h.logger.Printf("Error storing delivery report: %v", err)
		// Don't return an error to the webhook caller, as this might cause retries
		// Just log the error and return success
	}

	// Return success response
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// HandleSinchInboundMessage handles inbound messages from Sinch
func (h *WebhookHandler) HandleSinchInboundMessage(w http.ResponseWriter, r *http.Request) {
	// Read and parse the request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Printf("Error reading webhook body: %v", err)
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}

	// Parse the inbound message
	var message models.InboundSMSWebhookPayload
	if err := json.Unmarshal(body, &message); err != nil {
		h.logger.Printf("Error parsing inbound message: %v", err)
		http.Error(w, "Invalid inbound message format", http.StatusBadRequest)
		return
	}

	// Validate the message
	if message.From == "" {
		http.Error(w, "Sender (from) is required", http.StatusBadRequest)
		return
	}

	if message.To == "" {
		http.Error(w, "Recipient (to) is required", http.StatusBadRequest)
		return
	}

	// Create context with timeout
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	// Store the inbound message
	err = h.smsRepo.CreateInboundMessage(ctx, &message)
	if err != nil {
		h.logger.Printf("Error storing inbound message: %v", err)
		// Don't return an error to the webhook caller, as this might cause retries
		// Just log the error and return success
	}

	// Return success response
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
