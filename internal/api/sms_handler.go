package api

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

// SMSHandler handles SMS-related requests
type SMSHandler struct {
	logger *log.Logger
}

// NewSMSHandler creates a new SMS handler
func NewSMSHandler(logger *log.Logger) *SMSHandler {
	return &SMSHandler{
		logger: logger,
	}
}

// TestSMSRequest represents the request body for sending a test SMS
type TestSMSRequest struct {
	To      string `json:"to"`
	From    string `json:"from"`
	Message string `json:"message"`
}

// TestSMSResponse represents the response for a test SMS request
type TestSMSResponse struct {
	ID        string    `json:"id"`
	Status    string    `json:"status"`
	To        string    `json:"to"`
	From      string    `json:"from"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
}

// TestSendSMS handles the test send SMS endpoint
func (h *SMSHandler) TestSendSMS(w http.ResponseWriter, r *http.Request) {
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

	// In a real implementation, we would send the SMS through an SMS provider
	// For this test endpoint, we'll just simulate a successful response
	
	// Generate a fake message ID
	messageID := generateMessageID()

	// Create response
	response := TestSMSResponse{
		ID:        messageID,
		Status:    "sent",
		To:        req.To,
		From:      req.From,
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

// generateMessageID generates a unique message ID
func generateMessageID() string {
	// In a real implementation, this would generate a proper unique ID
	// For simplicity, we'll use a timestamp-based ID
	return "test-sms-" + time.Now().Format("20060102150405")
}
