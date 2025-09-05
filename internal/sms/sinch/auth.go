package sinch

import (
	"encoding/base64"
	"fmt"
	"net/http"
)

// AuthType represents the authentication type for Sinch API
type AuthType string

const (
	// APITokenAuth represents API token authentication
	APITokenAuth AuthType = "api_token"
	// BasicAuth represents basic authentication
	BasicAuth AuthType = "basic"
)

// TokenSource is an interface for providing authentication tokens
type TokenSource interface {
	// GetAuthHeader returns the authentication header value
	GetAuthHeader() (string, error)
	// AddAuthToRequest adds authentication to an HTTP request
	AddAuthToRequest(req *http.Request) error
}

// APITokenSource provides API token authentication for Sinch
type APITokenSource struct {
	APIToken string
}

// NewAPITokenSource creates a new API token source
func NewAPITokenSource(apiToken string) *APITokenSource {
	return &APITokenSource{
		APIToken: apiToken,
	}
}

// GetAuthHeader returns the Bearer token header value
func (s *APITokenSource) GetAuthHeader() (string, error) {
	if s.APIToken == "" {
		return "", fmt.Errorf("API token is required")
	}
	return fmt.Sprintf("Bearer %s", s.APIToken), nil
}

// AddAuthToRequest adds the Bearer token to the request
func (s *APITokenSource) AddAuthToRequest(req *http.Request) error {
	authHeader, err := s.GetAuthHeader()
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", authHeader)
	return nil
}

// BasicAuthSource provides basic authentication for Sinch
type BasicAuthSource struct {
	ServicePlanID string
	APIToken      string
}

// NewBasicAuthSource creates a new basic auth source
func NewBasicAuthSource(servicePlanID, apiToken string) *BasicAuthSource {
	return &BasicAuthSource{
		ServicePlanID: servicePlanID,
		APIToken:      apiToken,
	}
}

// GetAuthHeader returns the Basic auth header value
func (s *BasicAuthSource) GetAuthHeader() (string, error) {
	if s.ServicePlanID == "" || s.APIToken == "" {
		return "", fmt.Errorf("service plan ID and API token are required")
	}
	
	// Create basic auth string (username:password)
	auth := fmt.Sprintf("%s:%s", s.ServicePlanID, s.APIToken)
	
	// Encode to base64
	encodedAuth := base64.StdEncoding.EncodeToString([]byte(auth))
	
	return fmt.Sprintf("Basic %s", encodedAuth), nil
}

// AddAuthToRequest adds basic auth to the request
func (s *BasicAuthSource) AddAuthToRequest(req *http.Request) error {
	authHeader, err := s.GetAuthHeader()
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", authHeader)
	return nil
}
