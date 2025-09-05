package validation

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
)

// Common validation errors
var (
	ErrInvalidJSON     = errors.New("invalid JSON payload")
	ErrMissingField    = errors.New("missing required field")
	ErrInvalidField    = errors.New("invalid field value")
	ErrInvalidPhoneNumber = errors.New("invalid phone number format")
	ErrMessageTooLong  = errors.New("message exceeds maximum length")
)

// ValidationError represents a validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationErrors represents a collection of validation errors
type ValidationErrors struct {
	Errors []ValidationError `json:"errors"`
}

// Error returns a string representation of the validation errors
func (ve ValidationErrors) Error() string {
	if len(ve.Errors) == 0 {
		return "validation error"
	}

	var sb strings.Builder
	sb.WriteString("validation errors: ")
	for i, err := range ve.Errors {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(fmt.Sprintf("%s: %s", err.Field, err.Message))
	}
	return sb.String()
}

// Validator provides methods for validating request data
type Validator struct {
	Errors ValidationErrors
}

// NewValidator creates a new validator
func NewValidator() *Validator {
	return &Validator{
		Errors: ValidationErrors{
			Errors: []ValidationError{},
		},
	}
}

// Valid returns true if there are no validation errors
func (v *Validator) Valid() bool {
	return len(v.Errors.Errors) == 0
}

// AddError adds an error to the validator
func (v *Validator) AddError(field, message string) {
	v.Errors.Errors = append(v.Errors.Errors, ValidationError{
		Field:   field,
		Message: message,
	})
}

// Check adds an error if the condition is false
func (v *Validator) Check(ok bool, field, message string) {
	if !ok {
		v.AddError(field, message)
	}
}

// DecodeJSON decodes JSON from a request body into a target struct
func DecodeJSON(r *http.Request, target interface{}) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	err := decoder.Decode(target)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidJSON, err)
	}

	return nil
}

// ValidatePhoneNumber validates that a phone number is in E.164 format
func (v *Validator) ValidatePhoneNumber(value string, field string) {
	// E.164 format: +[country code][number]
	// Example: +12125551234
	pattern := `^\+[1-9]\d{1,14}$`
	matched, _ := regexp.MatchString(pattern, value)
	v.Check(matched, field, "must be in E.164 format (e.g., +12125551234)")
}

// ValidateRequired validates that a string is not empty
func (v *Validator) ValidateRequired(value string, field string) {
	v.Check(value != "", field, "is required")
}

// ValidateMaxLength validates that a string does not exceed a maximum length
func (v *Validator) ValidateMaxLength(value string, maxLength int, field string) {
	v.Check(len(value) <= maxLength, field, fmt.Sprintf("must not exceed %d characters", maxLength))
}

// ValidateMinLength validates that a string meets a minimum length
func (v *Validator) ValidateMinLength(value string, minLength int, field string) {
	v.Check(len(value) >= minLength, field, fmt.Sprintf("must be at least %d characters", minLength))
}

// ValidateURL validates that a string is a valid URL
func (v *Validator) ValidateURL(value string, field string) {
	if value == "" {
		return
	}

	// Simple URL validation - should start with http:// or https://
	pattern := `^https?://`
	matched, _ := regexp.MatchString(pattern, value)
	v.Check(matched, field, "must be a valid URL starting with http:// or https://")
}

// RespondWithError sends a JSON error response
func RespondWithError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

// RespondWithValidationErrors sends a JSON validation error response
func RespondWithValidationErrors(w http.ResponseWriter, errors ValidationErrors) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(errors)
}
