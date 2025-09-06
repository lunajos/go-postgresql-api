package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/Nerzal/gocloak/v13"
	"github.com/raging-racoons/api/internal/models"
)

// Common errors
var (
	ErrInvalidToken     = errors.New("invalid token")
	ErrTokenExpired     = errors.New("token expired")
	ErrUserNotFound     = errors.New("user not found")
	ErrKeycloakError    = errors.New("keycloak error")
	ErrInvalidAuthType  = errors.New("invalid authentication type")
)

// KeycloakConfig holds the configuration for Keycloak
type KeycloakConfig struct {
	ServerURL    string
	Realm        string
	ClientID     string
	ClientSecret string
}

// KeycloakService handles Keycloak authentication
type KeycloakService struct {
	client *gocloak.GoCloak
	config KeycloakConfig
	userRepo *models.UserRepository
}

// NewKeycloakService creates a new Keycloak service
func NewKeycloakService(config KeycloakConfig, userRepo *models.UserRepository) *KeycloakService {
	return &KeycloakService{
		client:   gocloak.NewClient(config.ServerURL),
		config:   config,
		userRepo: userRepo,
	}
}

// VerifyToken verifies a Keycloak token and returns the user info
func (s *KeycloakService) VerifyToken(ctx context.Context, tokenString string) (*gocloak.UserInfo, error) {
	// Decode and verify the token
	rptResult, err := s.client.RetrospectToken(ctx, tokenString, s.config.ClientID, s.config.ClientSecret, s.config.Realm)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}

	// Check if token is active
	if !*rptResult.Active {
		return nil, ErrInvalidToken
	}

	// Check if token is expired
	if rptResult.Exp != nil {
		expTime := time.Unix(int64(*rptResult.Exp), 0)
		if expTime.Before(time.Now()) {
			return nil, ErrTokenExpired
		}
	}

	// Get user info from token
	userInfo, err := s.client.GetUserInfo(ctx, tokenString, s.config.Realm)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrKeycloakError, err)
	}

	return userInfo, nil
}

// GetOrCreateUser gets a user by Keycloak ID or creates a new one if not found
func (s *KeycloakService) GetOrCreateUser(ctx context.Context, userInfo *gocloak.UserInfo) (*models.User, error) {
	// Check if user exists
	user, err := s.userRepo.FindByKeycloakID(*userInfo.Sub)
	if err == nil {
		// User found, update cached information
		user.Username = *userInfo.PreferredUsername
		user.Email = *userInfo.Email
		user.UpdatedAt = time.Now()
		err = s.userRepo.Update(user)
		if err != nil {
			return nil, fmt.Errorf("failed to update user: %w", err)
		}
		return user, nil
	}

	// User not found, create new user
	if err == models.ErrUserNotFound {
		newUser := &models.User{
			KeycloakID: *userInfo.Sub,
			Username:   *userInfo.PreferredUsername,
			Email:      *userInfo.Email,
			IsActive:   true,
			AuthType:   "keycloak",
		}

		err = s.userRepo.Create(newUser, "")
		if err != nil {
			return nil, fmt.Errorf("failed to create user: %w", err)
		}
		return newUser, nil
	}

	return nil, err
}

// KeycloakMiddleware is middleware that validates Keycloak tokens
func KeycloakMiddleware(keycloakService *KeycloakService) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get token from Authorization header
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, "Authorization header required", http.StatusUnauthorized)
				return
			}

			// Check if it's a bearer token
			if !strings.HasPrefix(authHeader, "Bearer ") {
				http.Error(w, "Invalid authorization format", http.StatusUnauthorized)
				return
			}

			// Extract token
			tokenString := strings.TrimPrefix(authHeader, "Bearer ")
			if tokenString == "" {
				http.Error(w, "Token required", http.StatusUnauthorized)
				return
			}

			// Verify token
			userInfo, err := keycloakService.VerifyToken(r.Context(), tokenString)
			if err != nil {
				http.Error(w, "Invalid token", http.StatusUnauthorized)
				return
			}

			// Get or create user
			user, err := keycloakService.GetOrCreateUser(r.Context(), userInfo)
			if err != nil {
				http.Error(w, "Failed to get or create user", http.StatusInternalServerError)
				return
			}

			// Add user to context
			ctx := context.WithValue(r.Context(), "user_id", fmt.Sprintf("%d", user.ID))
			ctx = context.WithValue(ctx, "username", user.Username)
			ctx = context.WithValue(ctx, "keycloak_id", user.KeycloakID)

			// Call the next handler with the updated context
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
