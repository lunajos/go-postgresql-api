package observability

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// RequestLogger is a middleware that logs HTTP requests
func RequestLogger(logger *Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			
			// Create a response writer wrapper to capture status code
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			
			// Process the request
			next.ServeHTTP(ww, r)
			
			// Calculate duration
			duration := time.Since(start)
			
			// Log the request
			logger.Info("HTTP Request", map[string]interface{}{
				"http.method":      r.Method,
				"http.url":         r.URL.String(),
				"http.path":        r.URL.Path,
				"http.status_code": ww.Status(),
				"http.duration_ms": duration.Milliseconds(),
				"http.remote_addr": r.RemoteAddr,
				"http.user_agent":  r.UserAgent(),
				"http.referer":     r.Referer(),
				"http.bytes_in":    r.ContentLength,
				"http.bytes_out":   ww.BytesWritten(),
				"http.route":       chi.RouteContext(r.Context()).RoutePattern(),
			})
		})
	}
}

// MetricsMiddleware is a middleware that collects HTTP request metrics
func MetricsMiddleware(metrics *MetricsCollector) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			
			// Create a response writer wrapper to capture status code
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			
			// Process the request
			next.ServeHTTP(ww, r)
			
			// Calculate duration
			duration := time.Since(start)
			
			// Get route pattern
			routePattern := chi.RouteContext(r.Context()).RoutePattern()
			if routePattern == "" {
				routePattern = "unknown"
			}
			
			// Record request count
			metrics.RecordMetric("counter", "http.requests.total", 1, map[string]interface{}{
				"method": r.Method,
				"path":   routePattern,
				"status": ww.Status(),
			})
			
			// Record request duration
			metrics.RecordMetric("histogram", "http.request.duration_ms", duration.Milliseconds(), map[string]interface{}{
				"method": r.Method,
				"path":   routePattern,
			})
			
			// Record response size
			metrics.RecordMetric("histogram", "http.response.size_bytes", ww.BytesWritten(), map[string]interface{}{
				"method": r.Method,
				"path":   routePattern,
			})
			
			// Record status code
			metrics.RecordMetric("counter", "http.response.status", 1, map[string]interface{}{
				"method": r.Method,
				"path":   routePattern,
				"status": ww.Status(),
			})
		})
	}
}

// RecoveryMiddleware is a middleware that recovers from panics and logs them
func RecoveryMiddleware(logger *Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rvr := recover(); rvr != nil {
					logger.Error("Panic recovered", map[string]interface{}{
						"error":           rvr,
						"http.method":     r.Method,
						"http.url":        r.URL.String(),
						"http.remote_addr": r.RemoteAddr,
						"http.user_agent": r.UserAgent(),
					})
					
					http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				}
			}()
			
			next.ServeHTTP(w, r)
		})
	}
}
