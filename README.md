# Proof of Concept REST API

A minimal REST API built with Go that provides a health endpoint.

## Features

- Health endpoint that returns status and API version
- Simple HTTP server using Go's standard library

## Getting Started

### Prerequisites

- Go 1.21 or higher

### Running the API

1. Clone this repository
2. Navigate to the project directory
3. Run the server:

```bash
go run main.go
```

The server will start on port 8080.

### API Endpoints

#### Health Check

```
GET /health
```

Response:
```json
{
  "status": "okay",
  "api_version": "1.0.0"
}
```

## Development

To make changes to the API, modify the `main.go` file and add new route handlers as needed.
