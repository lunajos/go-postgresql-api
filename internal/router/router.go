package router

import (
	"database/sql"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/raging-racoons/api/internal/api"
	"github.com/raging-racoons/api/internal/auth"
	"github.com/raging-racoons/api/internal/config"
	"github.com/raging-racoons/api/internal/database"
	"github.com/raging-racoons/api/internal/middleware"
	"github.com/raging-racoons/api/internal/models"
	"github.com/raging-racoons/api/internal/repository"
)

// Router is the main router for the application
type Router struct {
	chi             *chi.Mux
	db              interface{}
	sqlDB           *sql.DB // Keep a reference to the underlying sql.DB for compatibility
	logger          *log.Logger
	cfg             *config.Config
	version         string
	keycloakService *auth.KeycloakService
	smsHandler      *api.SinchSMSHandler
	webhookHandler  *api.WebhookHandler
	smsRepo         *repository.SMSRepository
}

// New creates a new router
func New(cfg *config.Config, db interface{}, version string, logger *log.Logger) *Router {
	// Extract the underlying sql.DB for compatibility
	var sqlDB *sql.DB
	switch typedDB := db.(type) {
	case *sql.DB:
		sqlDB = typedDB
	case *database.MetricsDB:
		sqlDB = typedDB.DB
	default:
		logger.Printf("Warning: Unknown database type: %T", db)
	}

	r := &Router{
		chi:     chi.NewRouter(),
		db:      db,
		sqlDB:   sqlDB,
		logger:  logger,
		cfg:     cfg,
		version: version,
	}

	// Add common middleware
	r.chi.Use(chimiddleware.RequestID)
	r.chi.Use(chimiddleware.RealIP)
	r.chi.Use(chimiddleware.Logger)
	r.chi.Use(chimiddleware.Recoverer)
	r.chi.Use(chimiddleware.Timeout(30 * time.Second))
	
	// Create repositories for authentication
	userRepo := models.NewUserRepository(r.sqlDB)
	
	// Configure API key authentication
	authConfig := middleware.DefaultAuthConfig()
	authConfig.Enabled = true // Enable API key authentication
	authConfig.DB = r.sqlDB // Pass database connection to middleware
	
	// For development, disable authentication to make testing easier
	authConfig.Enabled = false // Disable authentication for testing
	
	// Add API key authentication middleware
	r.chi.Use(middleware.Auth(authConfig))
	
	// Store Keycloak service in router for use in route groups
	if cfg.Keycloak.Enabled {
		// Create Keycloak service
		keycloakConfig := auth.KeycloakConfig{
			ServerURL:    cfg.Keycloak.ServerURL,
			Realm:        cfg.Keycloak.Realm,
			ClientID:     cfg.Keycloak.ClientID,
			ClientSecret: cfg.Keycloak.ClientSecret,
		}
		r.keycloakService = auth.NewKeycloakService(keycloakConfig, userRepo)
	}

	// Create SMS repository
	r.smsRepo = repository.NewSMSRepository(r.sqlDB)

	// Load SMS configuration
	smsConfig, err := config.LoadSMSConfig()
	if err != nil {
		logger.Printf("Warning: Failed to load SMS configuration: %v", err)
		// Continue without SMS handler
	} else {
		// Create SMS handler
		smsHandler, err := api.NewSinchSMSHandler(logger, smsConfig, r.sqlDB)
		if err != nil {
			logger.Printf("Warning: Failed to create SMS handler: %v", err)
			// Continue without SMS handler
		} else {
			r.smsHandler = smsHandler
		}
	}

	// Create webhook handler
	r.webhookHandler = api.NewWebhookHandler(logger, r.smsRepo)

	return r
}

// Handler returns the HTTP handler for the router
func (r *Router) Handler() http.Handler {
	// Register all routes
	r.registerHealthRoutes()
	r.registerAuthRoutes()
	r.registerAPIV1Routes()
	r.registerMessageAPIV1Routes()
	r.registerWebhookRoutes()
	r.registerSwaggerRoutes()

	return r.chi
}

// registerHealthRoutes registers the health check routes
func (r *Router) registerHealthRoutes() {
	// TODO: Implement health check handler
	r.chi.Get(r.cfg.Routes.HealthPath, func(w http.ResponseWriter, req *http.Request) {
		// This is a placeholder. Replace with your actual health check handler
		w.Write([]byte("OK"))
	})
}

// registerWebhookRoutes registers webhook routes
func (r *Router) registerWebhookRoutes() {
	// Create a router group for webhooks
	webhooks := chi.NewRouter()

	// Sinch webhook routes
	webhooks.Post("/sinch/delivery-report", r.webhookHandler.HandleSinchDeliveryReport)
	webhooks.Post("/sinch/inbound", r.webhookHandler.HandleSinchInboundMessage)

	// Mount the webhooks router to the main router
	r.chi.Mount("/webhooks", webhooks)
}

// registerAPIV1Routes registers the API v1 routes
func (r *Router) registerAPIV1Routes() {
	// Create a router group for API v1
	apiV1 := chi.NewRouter()

	// SMS routes
	if r.smsHandler != nil {
		// Use Sinch SMS handler if available
		apiV1.Post("/sms/send", r.smsHandler.SendSMS)
	} else {
		// Fallback to placeholder
		apiV1.Post("/sms/send", func(w http.ResponseWriter, req *http.Request) {
			w.Write([]byte("Send SMS endpoint (not configured)"))
		})
	}

	if r.smsHandler != nil {
		// Use Sinch SMS handler if available
		apiV1.Post("/sms/send-bulk", r.smsHandler.SendBulkSMS)
	} else {
		// Fallback to placeholder
		apiV1.Post("/sms/send-bulk", func(w http.ResponseWriter, req *http.Request) {
			w.Write([]byte("Send Bulk SMS endpoint (not configured)"))
		})
	}

	if r.smsHandler != nil {
		// Use Sinch SMS handler if available
		apiV1.Get("/sms/status/{id}", r.smsHandler.GetSMSStatus)
	} else {
		// Fallback to placeholder
		apiV1.Get("/sms/status/{id}", func(w http.ResponseWriter, req *http.Request) {
			id := chi.URLParam(req, "id")
			w.Write([]byte("SMS Status for ID: " + id + " (not configured)"))
		})
	}

	apiV1.Get("/sms/history", func(w http.ResponseWriter, req *http.Request) {
		// TODO: Implement get SMS history handler
		// This endpoint should:
		// 1. Parse query parameters for filtering (date range, status, etc.)
		// 2. Retrieve SMS history from your database
		// 3. Return the history in the response
		w.Write([]byte("SMS History endpoint"))
	})

	// Webhook routes within API v1
	apiV1.Post("/webhook/delivery-status", func(w http.ResponseWriter, req *http.Request) {
		// TODO: Implement delivery status webhook handler
		// This endpoint should:
		// 1. Parse the webhook payload
		// 2. Update the SMS status in your database
		// 3. Return a success response
		w.Write([]byte("Delivery Status Webhook endpoint"))
	})

	apiV1.Post("/webhook/inbound", func(w http.ResponseWriter, req *http.Request) {
		// TODO: Implement inbound webhook handler
		// This endpoint should:
		// 1. Parse the webhook payload for inbound SMS
		// 2. Process the inbound SMS (store in database, trigger notifications, etc.)
		// 3. Return a success response
		w.Write([]byte("Inbound Webhook endpoint"))
	})

	apiV1.Post("/webhook/sinch/delivery-status", func(w http.ResponseWriter, req *http.Request) {
		// TODO: Implement Sinch delivery status webhook handler
		// This endpoint should:
		// 1. Parse the Sinch-specific webhook payload
		// 2. Update the SMS status in your database
		// 3. Return a success response
		w.Write([]byte("Sinch Delivery Status Webhook endpoint"))
	})

	apiV1.Post("/webhook/sinch/inbound", func(w http.ResponseWriter, req *http.Request) {
		// TODO: Implement Sinch inbound webhook handler
		// This endpoint should:
		// 1. Parse the Sinch-specific webhook payload for inbound SMS
		// 2. Process the inbound SMS (store in database, trigger notifications, etc.)
		// 3. Return a success response
		w.Write([]byte("Sinch Inbound Webhook endpoint"))
	})

	// Mount the API v1 router to the main router
	r.chi.Mount(r.cfg.Routes.ApiV1Path, apiV1)
}

// registerMessageAPIV1Routes registers the Message API v1 routes
func (r *Router) registerMessageAPIV1Routes() {
	// Create a router group for Message API v1
	messageAPIV1 := chi.NewRouter()
	
	// Create basic SMS handler for test endpoints if Sinch handler is not available
	var smsHandler *api.SMSHandler
	if r.smsHandler == nil {
		smsHandler = api.NewSMSHandler(r.logger)
	}

	// Message API routes
	// TODO: Implement Message API handlers
	if r.smsHandler != nil {
		// Use Sinch SMS handler if available
		messageAPIV1.Post("/send-sms", r.smsHandler.SendSMS)
	} else {
		// Fallback to placeholder
		messageAPIV1.Post("/send-sms", func(w http.ResponseWriter, req *http.Request) {
			w.Write([]byte("Message API Send SMS endpoint (not configured)"))
		})
	}

	messageAPIV1.Post("/send-mms", func(w http.ResponseWriter, req *http.Request) {
		// TODO: Implement send MMS handler
		// This endpoint should:
		// 1. Parse the request body for MMS details (recipient, message, media, etc.)
		// 2. Validate the input
		// 3. Send the MMS through your MMS provider
		// 4. Return a response with the MMS ID and status
		w.Write([]byte("Send MMS endpoint"))
	})

	messageAPIV1.Post("/message-stats", func(w http.ResponseWriter, req *http.Request) {
		// TODO: Implement message stats handler
		// This endpoint should:
		// 1. Parse the request body for stats criteria
		// 2. Query your database for message statistics
		// 3. Return the stats in the response
		w.Write([]byte("Message Stats endpoint"))
	})

	messageAPIV1.Post("/number-lookup", func(w http.ResponseWriter, req *http.Request) {
		// TODO: Implement number lookup handler
		// This endpoint should:
		// 1. Parse the request body for the phone number
		// 2. Perform a lookup using a phone number validation service
		// 3. Return the lookup results
		w.Write([]byte("Number Lookup endpoint"))
	})

	messageAPIV1.Post("/batch-number-lookup", func(w http.ResponseWriter, req *http.Request) {
		// TODO: Implement batch number lookup handler
		// This endpoint should:
		// 1. Parse the request body for multiple phone numbers
		// 2. Perform lookups using a phone number validation service
		// 3. Return the batch lookup results
		w.Write([]byte("Batch Number Lookup endpoint"))
	})

	// Configuration routes
	messageAPIV1.Get("/config/{number}/{channel}/webhooks", func(w http.ResponseWriter, req *http.Request) {
		// TODO: Implement get webhook configuration handler
		// This endpoint should:
		// 1. Get the number and channel from URL parameters
		// 2. Retrieve webhook configuration from your database
		// 3. Return the configuration in the response
		number := chi.URLParam(req, "number")
		channel := chi.URLParam(req, "channel")
		w.Write([]byte("Get Webhook Config for " + number + " on " + channel))
	})

	messageAPIV1.Post("/config/{number}/{channel}/webhooks", func(w http.ResponseWriter, req *http.Request) {
		// TODO: Implement update webhook configuration handler
		// This endpoint should:
		// 1. Get the number and channel from URL parameters
		// 2. Parse the request body for webhook configuration
		// 3. Update the configuration in your database
		// 4. Return a success response
		number := chi.URLParam(req, "number")
		channel := chi.URLParam(req, "channel")
		w.Write([]byte("Update Webhook Config for " + number + " on " + channel))
	})

	messageAPIV1.Get("/config/{number}/{channel}/sending", func(w http.ResponseWriter, req *http.Request) {
		// TODO: Implement get sending configuration handler
		// This endpoint should:
		// 1. Get the number and channel from URL parameters
		// 2. Retrieve sending configuration from your database
		// 3. Return the configuration in the response
		number := chi.URLParam(req, "number")
		channel := chi.URLParam(req, "channel")
		w.Write([]byte("Get Sending Config for " + number + " on " + channel))
	})

	messageAPIV1.Post("/config/{number}/{channel}/sending", func(w http.ResponseWriter, req *http.Request) {
		// TODO: Implement update sending configuration handler
		// This endpoint should:
		// 1. Get the number and channel from URL parameters
		// 2. Parse the request body for sending configuration
		// 3. Update the configuration in your database
		// 4. Return a success response
		number := chi.URLParam(req, "number")
		channel := chi.URLParam(req, "channel")
		w.Write([]byte("Update Sending Config for " + number + " on " + channel))
	})

	messageAPIV1.Get("/config/{number}/{channel}/opt-out", func(w http.ResponseWriter, req *http.Request) {
		// TODO: Implement get opt-out configuration handler
		// This endpoint should:
		// 1. Get the number and channel from URL parameters
		// 2. Retrieve opt-out configuration from your database
		// 3. Return the configuration in the response
		number := chi.URLParam(req, "number")
		channel := chi.URLParam(req, "channel")
		w.Write([]byte("Get Opt-out Config for " + number + " on " + channel))
	})

	messageAPIV1.Post("/config/{number}/{channel}/opt-out", func(w http.ResponseWriter, req *http.Request) {
		// TODO: Implement update opt-out configuration handler
		// This endpoint should:
		// 1. Get the number and channel from URL parameters
		// 2. Parse the request body for opt-out configuration
		// 3. Update the configuration in your database
		// 4. Return a success response
		number := chi.URLParam(req, "number")
		channel := chi.URLParam(req, "channel")
		w.Write([]byte("Update Opt-out Config for " + number + " on " + channel))
	})

	// Test endpoints
	if r.smsHandler != nil {
		// Use Sinch SMS handler for test endpoint if available
		messageAPIV1.Post("/test/send-sms", r.smsHandler.TestSendSMS)
	} else if smsHandler != nil {
		// Fallback to basic SMS handler
		messageAPIV1.Post("/test/send-sms", smsHandler.TestSendSMS)
	} else {
		// Last resort fallback
		messageAPIV1.Post("/test/send-sms", func(w http.ResponseWriter, req *http.Request) {
			w.Write([]byte("Test Send SMS endpoint (not configured)"))
		})
	}

	messageAPIV1.Post("/test/send-bulk-sms", func(w http.ResponseWriter, req *http.Request) {
		// TODO: Implement test send bulk SMS handler
		// This endpoint should:
		// 1. Parse the request body for test bulk SMS details
		// 2. Send test SMS messages (possibly to test numbers or in sandbox mode)
		// 3. Return a response with the test bulk SMS ID and status
		w.Write([]byte("Test Send Bulk SMS endpoint"))
	})

	messageAPIV1.Post("/test/trigger-webhook", func(w http.ResponseWriter, req *http.Request) {
		// TODO: Implement test trigger webhook handler
		// This endpoint should:
		// 1. Parse the request body for webhook details
		// 2. Trigger a test webhook to the specified URL
		// 3. Return a response with the webhook result
		w.Write([]byte("Test Trigger Webhook endpoint"))
	})

	messageAPIV1.Get("/test/status/{id}", func(w http.ResponseWriter, req *http.Request) {
		// TODO: Implement test get status handler
		// This endpoint should:
		// 1. Get the test message ID from the URL parameter
		// 2. Retrieve the test message status
		// 3. Return the status in the response
		id := chi.URLParam(req, "id")
		w.Write([]byte("Test Status for ID: " + id))
	})

	// Mount the Message API v1 router to the main router
	r.chi.Mount(r.cfg.Routes.MessageApiV1Path, messageAPIV1)
}

// registerLegacyWebhookRoutes registers the legacy webhook routes
func (r *Router) registerLegacyWebhookRoutes() {
	// TODO: Implement webhook handlers
	r.chi.Post(r.cfg.Routes.WebhookPath+"/receive", func(w http.ResponseWriter, req *http.Request) {
		// TODO: Implement webhook receive handler
		// This endpoint should:
		// 1. Parse the webhook payload
		// 2. Process the webhook (store in database, trigger notifications, etc.)
		// 3. Return a success response
		w.Write([]byte("Webhook Receive endpoint"))
	})
}

// registerSwaggerRoutes registers the Swagger documentation routes
func (r *Router) registerSwaggerRoutes() {
	// TODO: Implement Swagger documentation
	// This is typically handled by a Swagger UI handler
	// You'll need to add the swagger package to your dependencies
	r.chi.Get(r.cfg.Routes.SwaggerPath+"/*", func(w http.ResponseWriter, req *http.Request) {
		// This is a placeholder. Replace with your actual Swagger handler
		w.Write([]byte("Swagger Documentation"))
	})
}
