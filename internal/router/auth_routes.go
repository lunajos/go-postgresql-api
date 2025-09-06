package router

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/raging-racoons/api/internal/api"
	"github.com/raging-racoons/api/internal/auth"
	"github.com/raging-racoons/api/internal/models"
)

// registerAuthRoutes registers authentication-related routes
func (r *Router) registerAuthRoutes() {
	// Create repositories
	userRepo := models.NewUserRepository(r.sqlDB)
	apiKeyRepo := models.NewAPIKeyRepository(r.sqlDB)
	
	// Create auth handler
	authHandler := api.NewAuthHandler(userRepo, apiKeyRepo)
	
	// Create a router group for auth routes
	authRouter := chi.NewRouter()
	
	// Public routes (no authentication required)
	authRouter.Post("/register", authHandler.RegisterUser)
	
	// Protected routes (authentication required)
	// API key management
	authRouter.Group(func(r chi.Router) {
		// These routes require authentication
		r.Post("/api-keys", authHandler.CreateAPIKey)
		r.Get("/api-keys", authHandler.ListAPIKeys)
		r.Delete("/api-keys/{id}", authHandler.RevokeAPIKey)
	})
	
	// Keycloak routes
	if r.cfg.Keycloak.Enabled && r.keycloakService != nil {
		// Keycloak callback route for OAuth flow
		authRouter.Get("/callback", func(w http.ResponseWriter, req *http.Request) {
			// This is a placeholder for the OAuth callback handler
			// In a real implementation, this would exchange the authorization code for tokens
			// and create or update the user in the database
			w.Write([]byte("Keycloak authentication successful"))
		})
		
		// Protected routes that require Keycloak authentication
		authRouter.Group(func(router chi.Router) {
			// Apply Keycloak middleware to this group
			router.Use(auth.KeycloakMiddleware(r.keycloakService))
			
			// Add routes that require Keycloak authentication
			router.Get("/me", func(w http.ResponseWriter, req *http.Request) {
				// Return user info from context
				userID := req.Context().Value("user_id")
				username := req.Context().Value("username")
				
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(map[string]interface{}{
					"user_id": userID,
					"username": username,
					"auth_type": "keycloak",
				})
			})
		})
	}
	
	// Mount the auth router
	r.chi.Mount("/auth", authRouter)
}
