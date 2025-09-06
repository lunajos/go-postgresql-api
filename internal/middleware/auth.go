package middleware

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/raging-racoons/api/internal/models"
)

// Authentication methods
const (
	// AuthMethodAPIKey represents API key authentication
	AuthMethodAPIKey = "api_key"
	
	// AuthMethodBearer represents JWT bearer token authentication
	AuthMethodBearer = "bearer"
	
	// AuthMethodBasic represents HTTP basic authentication
	AuthMethodBasic = "basic"
)

// Authentication errors
var (
	ErrMissingAuth      = errors.New("missing authentication")
	ErrInvalidAuth      = errors.New("invalid authentication")
	ErrExpiredAuth      = errors.New("expired authentication")
	ErrInsufficientAuth = errors.New("insufficient permissions")
)

// contextKey is a custom type for context keys to avoid collisions
type contextKey string

// Context keys
const (
	// UserIDKey is the context key for user ID
	UserIDKey = contextKey("user_id")
	
	// UserRoleKey is the context key for user role
	UserRoleKey = contextKey("user_role")
)

// AuthConfig holds authentication configuration
type AuthConfig struct {
	// Enabled determines whether authentication is enabled
	Enabled bool
	
	// Method is the authentication method to use
	Method string
	
	// APIKeyHeader is the header name for API key authentication
	APIKeyHeader string
	
	// JWTSecret is the secret for JWT authentication
	JWTSecret string
	
	// JWTIssuer is the issuer for JWT authentication
	JWTIssuer string
	
	// JWTExpiration is the expiration time for JWT tokens in seconds
	JWTExpiration int
	
	// DB is the database connection for authentication
	DB *sql.DB
}

// DefaultAuthConfig returns the default authentication configuration
func DefaultAuthConfig() AuthConfig {
	return AuthConfig{
		Enabled:      true,
		Method:       AuthMethodAPIKey,
		APIKeyHeader: "X-API-Key",
		JWTSecret:    "change-me-in-production",
		JWTIssuer:    "raging-racoons-api",
		JWTExpiration: 3600, // 1 hour
	}
}

// Auth is a middleware that handles authentication
func Auth(config AuthConfig) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Skip authentication if disabled
			if !config.Enabled {
				next.ServeHTTP(w, r)
				return
			}

			var userID string
			var err error

			// Choose authentication method
			switch config.Method {
			case AuthMethodAPIKey:
				userID, err = authenticateAPIKey(r, config)
			case AuthMethodBearer:
				userID, err = authenticateBearer(r, config)
			case AuthMethodBasic:
				userID, err = authenticateBasic(r, config)
			default:
				http.Error(w, "Unsupported authentication method", http.StatusInternalServerError)
				return
			}

			// Handle authentication errors
			if err != nil {
				switch err {
				case ErrMissingAuth:
					http.Error(w, "Authentication required", http.StatusUnauthorized)
				case ErrInvalidAuth:
					http.Error(w, "Invalid authentication", http.StatusUnauthorized)
				case ErrExpiredAuth:
					http.Error(w, "Authentication expired", http.StatusUnauthorized)
				case ErrInsufficientAuth:
					http.Error(w, "Insufficient permissions", http.StatusForbidden)
				default:
					http.Error(w, "Authentication error", http.StatusInternalServerError)
				}
				return
			}

			// Add user ID to context
			ctx := context.WithValue(r.Context(), UserIDKey, userID)
			
			// Call the next handler with the updated context
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// authenticateAPIKey authenticates a request using API key
func authenticateAPIKey(r *http.Request, config AuthConfig) (string, error) {
	// Check if DB is available
	if config.DB == nil {
		return "", errors.New("database connection not available")
	}

	// Get API key from header
	apiKey := r.Header.Get(config.APIKeyHeader)
	if apiKey == "" {
		return "", ErrMissingAuth
	}

	// Create API key repository
	apiKeyRepo := models.NewAPIKeyRepository(config.DB)

	// Validate API key
	apiKeyObj, err := apiKeyRepo.ValidateAPIKey(apiKey)
	if err != nil {
		switch err {
		case models.ErrAPIKeyNotFound:
			return "", ErrInvalidAuth
		case models.ErrAPIKeyInactive:
			return "", ErrInvalidAuth
		case models.ErrAPIKeyExpired:
			return "", ErrExpiredAuth
		default:
			return "", err
		}
	}

	// Create user repository
	userRepo := models.NewUserRepository(config.DB)

	// Get user by ID
	user, err := userRepo.FindByID(apiKeyObj.UserID)
	if err != nil {
		return "", ErrInvalidAuth
	}

	// Check if user is active
	if !user.IsActive {
		return "", ErrInvalidAuth
	}

	// Return user ID as string
	return fmt.Sprintf("%d", user.ID), nil
}

// authenticateBearer authenticates a request using JWT bearer token
func authenticateBearer(r *http.Request, config AuthConfig) (string, error) {
	// TODO: Implement JWT bearer token authentication
	// 1. Get authorization header
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return "", ErrMissingAuth
	}

	// 2. Check if it's a bearer token
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return "", ErrInvalidAuth
	}

	// 3. Extract token
	token := strings.TrimPrefix(authHeader, "Bearer ")
	if token == "" {
		return "", ErrInvalidAuth
	}

	// 4. Validate JWT token
	// This is a placeholder implementation
	if token == "valid-jwt-token" {
		return "test-user", nil
	}

	return "", ErrInvalidAuth
}

// authenticateBasic authenticates a request using HTTP basic authentication
func authenticateBasic(r *http.Request, config AuthConfig) (string, error) {
	// TODO: Implement HTTP basic authentication
	// 1. Get username and password from Authorization header
	username, password, ok := r.BasicAuth()
	if !ok {
		return "", ErrMissingAuth
	}

	// 2. Validate username and password against database or configuration
	// This is a placeholder implementation
	if username == "admin" && password == "password" {
		return username, nil
	}

	return "", ErrInvalidAuth
}
