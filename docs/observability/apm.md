# Elastic APM Integration

This document describes the Elastic APM (Application Performance Monitoring) integration in the Raging Racoons API.

## Overview

Elastic APM provides distributed tracing, real-time performance monitoring, and error tracking for our Go application. It helps us understand how our application is performing and identify bottlenecks or issues.

## Components

The APM integration consists of the following components:

1. **APM Agent**: The Go APM agent that collects performance data from our application
2. **APM Server**: The server that receives data from the APM agent and sends it to Elasticsearch
3. **Elasticsearch**: Stores the APM data
4. **Kibana**: Visualizes the APM data

## Configuration

APM is configured through environment variables in the `.env` file:

```
# Elastic APM configuration
ELASTIC_APM_SERVER_URL=http://192.168.1.195:8200
ELASTIC_APM_SERVICE_NAME=raging-racoons-api
ELASTIC_APM_SERVICE_VERSION=dev
ELASTIC_APM_ENVIRONMENT=development
ELASTIC_APM_SECRET_TOKEN=
ELASTIC_APM_ENABLED=true
ELASTIC_APM_TRANSACTION_SAMPLE_RATE=1.0
ELASTIC_APM_CAPTURE_BODY=all
ELASTIC_APM_CAPTURE_HEADERS=true
```

## Implementation Details

### APM Configuration

The APM configuration is loaded in the `config` package:

```go
// internal/config/apm.go
type APMConfig struct {
    ServerURL             string
    ServiceName           string
    ServiceVersion        string
    Environment           string
    SecretToken           string
    Enabled               bool
    TransactionSampleRate float64
    CaptureBody           string
    CaptureHeaders        bool
    StackTraceLimit       int
    SpanFramesMinDuration time.Duration
}
```

### APM Tracer

The APM tracer is implemented in the `observability` package:

```go
// internal/observability/apm.go
type APMTracer struct {
    tracer *apm.Tracer
    config *config.APMConfig
}
```

### HTTP Middleware

APM HTTP middleware is added to the router to trace HTTP requests:

```go
// internal/router/observability.go
if obs.APMTracer != nil {
    r.chi.Use(func(next http.Handler) http.Handler {
        return obs.APMTracer.WrapHandler(next)
    })
}
```

### Database Tracing

Database operations are traced using the APM SQL driver:

```go
// internal/observability/apm.go
func (a *APMTracer) WrapDB(db *sql.DB) *sql.DB {
    // The instrumentation happens automatically through the imported driver
    return db
}
```

## Usage

### Manual Transaction Creation

```go
// Start a new transaction
tx, ctx := apmTracer.StartTransaction("transaction-name", "transaction-type")
defer tx.End()

// Add spans to the transaction
span, spanCtx := apm.StartSpan(ctx, "operation-name", "operation-type")
// Do work...
span.End()

// Capture errors
err := doSomething()
if err != nil {
    apmTracer.CaptureError(ctx, err)
}
```

### Viewing APM Data

APM data can be viewed in Kibana at:

```
http://192.168.1.195:5601/app/apm
```

## Testing

A test script is provided to verify the APM integration:

```
go run scripts/test-apm.go
```

This script tests:
1. Manual transaction creation
2. HTTP instrumentation
3. Database instrumentation

## Troubleshooting

If APM data is not appearing in Kibana:

1. Check that the APM server is running and accessible
2. Verify that the environment variables are correctly set
3. Check the application logs for any APM-related errors
4. Ensure that the APM agent is properly initialized in the application

## References

- [Elastic APM Go Agent Documentation](https://www.elastic.co/guide/en/apm/agent/go/current/introduction.html)
- [Elastic APM Server Documentation](https://www.elastic.co/guide/en/apm/server/current/index.html)
- [Elastic APM Kibana App Documentation](https://www.elastic.co/guide/en/kibana/current/apm.html)
