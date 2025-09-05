package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/raging-racoons/api/internal/models"
	"github.com/raging-racoons/api/internal/validation"
)

// AuthHandler handles authentication-related requests
type AuthHandler struct {
	userRepo   *models.UserRepository
	apiKeyRepo *models.APIKeyRepository
}

// NewAuthHandler creates a new authentication handler
func NewAuthHandler(userRepo *models.UserRepository, apiKeyRepo *models.APIKeyRepository) *AuthHandler {
	return &AuthHandler{
		userRepo:   userRepo,
		apiKeyRepo: apiKeyRepo,
	}
}

// CreateAPIKeyRequest represents a request to create a new API key
type CreateAPIKeyRequest struct {
	Name      string     `json:"name"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// CreateAPIKey creates a new API key for the authenticated user
func (h *AuthHandler) CreateAPIKey(w http.ResponseWriter, r *http.Request) {
	// Get user ID from context
	userIDStr, ok := r.Context().Value("user_id").(string)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Parse user ID
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusInternalServerError)
		return
	}

	// Parse request body
	var req CreateAPIKeyRequest
	if err := validation.DecodeJSON(r, &req); err != nil {
		validation.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Validate request
	v := validation.NewValidator()
	v.ValidateRequired(req.Name, "name")
	v.ValidateMaxLength(req.Name, 100, "name")

	if !v.Valid() {
		validation.RespondWithValidationErrors(w, v.Errors)
		return
	}

	// Create API key
	apiKey, err := h.apiKeyRepo.Create(userID, req.Name, req.ExpiresAt)
	if err != nil {
		if err == models.ErrDuplicateAPIKey {
			validation.RespondWithError(w, http.StatusBadRequest, "API key name already exists")
			return
		}
		http.Error(w, "Failed to create API key", http.StatusInternalServerError)
		return
	}

	// Return API key
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(apiKey)
}

// ListAPIKeys lists all API keys for the authenticated user
func (h *AuthHandler) ListAPIKeys(w http.ResponseWriter, r *http.Request) {
	// Get user ID from context
	userIDStr, ok := r.Context().Value("user_id").(string)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Parse user ID
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusInternalServerError)
		return
	}

	// Get API keys
	apiKeys, err := h.apiKeyRepo.GetUserAPIKeys(userID)
	if err != nil {
		http.Error(w, "Failed to get API keys", http.StatusInternalServerError)
		return
	}

	// Return API keys
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(apiKeys)
}

// RevokeAPIKey revokes an API key
func (h *AuthHandler) RevokeAPIKey(w http.ResponseWriter, r *http.Request) {
	// Get user ID from context
	userIDStr, ok := r.Context().Value("user_id").(string)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Parse user ID
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusInternalServerError)
		return
	}

	// Get API key ID from URL
	apiKeyIDStr := chi.URLParam(r, "id")
	apiKeyID, err := strconv.Atoi(apiKeyIDStr)
	if err != nil {
		validation.RespondWithError(w, http.StatusBadRequest, "Invalid API key ID")
		return
	}

	// Revoke API key
	err = h.apiKeyRepo.Deactivate(apiKeyID, userID)
	if err != nil {
		if err == models.ErrAPIKeyNotFound {
			http.Error(w, "API key not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to revoke API key", http.StatusInternalServerError)
		return
	}

	// Return success
	w.WriteHeader(http.StatusNoContent)
}

// RegisterUser registers a new user
func (h *AuthHandler) RegisterUser(w http.ResponseWriter, r *http.Request) {
	// Parse request body
	var req struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := validation.DecodeJSON(r, &req); err != nil {
		validation.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Create user model from request
	user := models.User{
		Username: req.Username,
		Email:    req.Email,
	}

	// Validate request
	v := validation.NewValidator()
	v.ValidateRequired(user.Username, "username")
	v.ValidateRequired(user.Email, "email")
	v.ValidateRequired(req.Password, "password")
	v.ValidateMinLength(req.Password, 8, "password")

	if !v.Valid() {
		validation.RespondWithValidationErrors(w, v.Errors)
		return
	}

	// Create user
	user.IsActive = true
	err := h.userRepo.Create(&user, req.Password)
	if err != nil {
		if err == models.ErrDuplicateUsername {
			validation.RespondWithError(w, http.StatusBadRequest, "Username already exists")
			return
		}
		if err == models.ErrDuplicateEmail {
			validation.RespondWithError(w, http.StatusBadRequest, "Email already exists")
			return
		}
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	// Return user without password hash
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}
