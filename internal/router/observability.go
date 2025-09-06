package router

import (
	"net/http"
	"github.com/raging-racoons/api/internal/observability"
)

// UseObservability adds observability middleware to the router
func (r *Router) UseObservability(obs *observability.ObservabilityComponents) {
	// Replace standard middleware with observability middleware
	// Remove the default logger middleware
	r.chi.Use(observability.RequestLogger(obs.Logger))
	r.chi.Use(observability.MetricsMiddleware(obs.MetricsCollector))
	r.chi.Use(observability.RecoveryMiddleware(obs.Logger))
	
	// Add APM middleware if available
	if obs.APMTracer != nil {
		// Use APM middleware directly instead of wrapping the router
		r.chi.Use(func(next http.Handler) http.Handler {
			return obs.APMTracer.WrapHandler(next)
		})
	}
}
