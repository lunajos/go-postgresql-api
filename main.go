package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// API version - this would typically come from a build process or config file
const apiVersion = "1.0.0"

// HealthResponse represents the structure of the health endpoint response
type HealthResponse struct {
	Status     string `json:"status"`      // Status of the API
	APIVersion string `json:"api_version"` // Current version of the API
}

// handleHealth is the handler function for the /health endpoint
// It returns a simple JSON response with status "okay" and the current API version
func handleHealth(w http.ResponseWriter, r *http.Request) {
	// Set content type header to application/json
	w.Header().Set("Content-Type", "application/json")
	
	// Create response object
	response := HealthResponse{
		Status:     "okay",
		APIVersion: apiVersion,
	}
	
	// Marshal the response to JSON
	jsonResponse, err := json.Marshal(response)
	if err != nil {
		// If marshaling fails, return an internal server error
		http.Error(w, "Failed to generate response", http.StatusInternalServerError)
		log.Printf("Error marshaling JSON: %v", err)
		return
	}
	
	// Write the JSON response
	w.WriteHeader(http.StatusOK)
	w.Write(jsonResponse)
	
	// Log the request for monitoring purposes
	log.Printf("Health check requested from %s - Status: okay", r.RemoteAddr)
}

// setupRoutes configures all the routes for our API
func setupRoutes() {
	// Register the health endpoint handler
	http.HandleFunc("/health", handleHealth)
	
	// Additional routes would be registered here
}

func main() {
	// Configure the routes
	setupRoutes()
	
	// Define the server address and port
	serverAddr := ":8080"
	
	// Log that the server is starting
	fmt.Printf("Starting API server on %s\n", serverAddr)
	fmt.Printf("Health endpoint available at http://localhost%s/health\n", serverAddr)
	
	// Start the HTTP server
	// This is a blocking call that will run until the server is stopped
	err := http.ListenAndServe(serverAddr, nil)
	
	// If the server fails to start, log the error and exit
	if err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
