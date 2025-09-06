package observability

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/raging-racoons/api/internal/config"
	"go.elastic.co/apm/module/apmchiv5/v2"
	"go.elastic.co/apm/module/apmhttp/v2"
	_ "go.elastic.co/apm/module/apmsql/v2/pq" // Register PostgreSQL driver with APM
	"go.elastic.co/apm/v2"
)

// APMTracer represents the APM tracer for the application
type APMTracer struct {
	tracer *apm.Tracer
	config *config.APMConfig
}

// NewAPMTracer creates a new APM tracer
func NewAPMTracer(cfg *config.APMConfig) *APMTracer {
	if cfg == nil || !cfg.Enabled {
		return nil
	}

	// APM tracer is automatically initialized using environment variables
	// No need to explicitly create it, just get the global tracer
	tracer := apm.DefaultTracer()

	return &APMTracer{
		tracer: tracer,
		config: cfg,
	}
}

// WrapHandler wraps an HTTP handler with APM transaction tracking
func (a *APMTracer) WrapHandler(h http.Handler) http.Handler {
	if a == nil || a.tracer == nil {
		return h
	}
	return apmhttp.Wrap(h)
}

// WrapChiRouter wraps a Chi router with APM middleware
func (a *APMTracer) WrapChiRouter(router http.Handler) http.Handler {
	if a == nil || a.tracer == nil {
		return router
	}
	return apmchiv5.Middleware()(router)
}

// WrapDB wraps a database connection with APM tracing
func (a *APMTracer) WrapDB(db *sql.DB) *sql.DB {
	// We don't need to wrap the DB since the pq driver is already registered with APM
	// The instrumentation happens automatically through the imported driver
	return db
}

// StartTransaction starts a new transaction
func (a *APMTracer) StartTransaction(name, transactionType string) (*apm.Transaction, context.Context) {
	if a == nil || a.tracer == nil {
		return nil, context.Background()
	}
	tx := a.tracer.StartTransaction(name, transactionType)
	ctx := apm.ContextWithTransaction(context.Background(), tx)
	return tx, ctx
}

// CaptureError captures an error
func (a *APMTracer) CaptureError(ctx context.Context, err error) {
	if a == nil || a.tracer == nil || err == nil {
		return
	}
	e := a.tracer.Recovered(err)
	e.SetTransaction(apm.TransactionFromContext(ctx))
	e.Send()
}

// Close closes the APM tracer
func (a *APMTracer) Close() {
	if a == nil || a.tracer == nil {
		return
	}
	a.tracer.Flush(nil)
}
