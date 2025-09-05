package sinch

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// ErrorResponse represents a Sinch API error response
type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Status  int    `json:"status"`
}

// Error returns a string representation of the error
func (e *ErrorResponse) Error() string {
	return fmt.Sprintf("Sinch API error: code=%s, message=%s, status=%d", e.Code, e.Message, e.Status)
}

// APIError represents an error from the Sinch API
type APIError struct {
	StatusCode int
	Err        *ErrorResponse
}

// Error returns a string representation of the API error
func (e *APIError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return fmt.Sprintf("Sinch API error: status=%d", e.StatusCode)
}

// ParseErrorResponse parses an error response from the Sinch API
func ParseErrorResponse(resp *http.Response) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return &APIError{
			StatusCode: resp.StatusCode,
			Err: &ErrorResponse{
				Code:    "unknown",
				Message: "Failed to read error response body",
				Status:  resp.StatusCode,
			},
		}
	}

	var errorResp ErrorResponse
	if err := json.Unmarshal(body, &errorResp); err != nil {
		// If we can't parse the JSON, create a generic error
		return &APIError{
			StatusCode: resp.StatusCode,
			Err: &ErrorResponse{
				Code:    "unknown",
				Message: string(body),
				Status:  resp.StatusCode,
			},
		}
	}

	return &APIError{
		StatusCode: resp.StatusCode,
		Err:        &errorResp,
	}
}

// IsRateLimitError checks if the error is a rate limit error
func IsRateLimitError(err error) bool {
	if apiErr, ok := err.(*APIError); ok {
		return apiErr.StatusCode == http.StatusTooManyRequests
	}
	return false
}

// IsAuthError checks if the error is an authentication error
func IsAuthError(err error) bool {
	if apiErr, ok := err.(*APIError); ok {
		return apiErr.StatusCode == http.StatusUnauthorized || apiErr.StatusCode == http.StatusForbidden
	}
	return false
}

// IsNotFoundError checks if the error is a not found error
func IsNotFoundError(err error) bool {
	if apiErr, ok := err.(*APIError); ok {
		return apiErr.StatusCode == http.StatusNotFound
	}
	return false
}

// IsBadRequestError checks if the error is a bad request error
func IsBadRequestError(err error) bool {
	if apiErr, ok := err.(*APIError); ok {
		return apiErr.StatusCode == http.StatusBadRequest
	}
	return false
}

// IsServerError checks if the error is a server error
func IsServerError(err error) bool {
	if apiErr, ok := err.(*APIError); ok {
		return apiErr.StatusCode >= 500
	}
	return false
}
