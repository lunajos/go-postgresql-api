# Local Development Guide

This document provides step-by-step instructions for setting up and running the Raging Racoons API locally.

## Prerequisites

Before you begin, ensure you have the following installed:

- [Go](https://golang.org/doc/install) (version 1.18 or later)
- [Docker](https://docs.docker.com/get-docker/) and [Docker Compose](https://docs.docker.com/compose/install/)
- [Git](https://git-scm.com/downloads)

## Setup Steps

### 1. Clone the Repository

```bash
git clone https://github.com/raging-racoons/api.git
cd api
```

### 2. Set Up Environment Variables

Copy the example environment file:

```bash
cp .env.example .env
```

Edit the `.env` file with your preferred settings. For local development with Docker, the default values should work fine:

```
# Server configuration
SERVER_HOST=0.0.0.0
SERVER_PORT=8080
SERVER_READ_TIMEOUT=5s
SERVER_WRITE_TIMEOUT=10s
SERVER_IDLE_TIMEOUT=120s

# Database configuration
DB_HOST=postgres  # Use 'postgres' when running with docker-compose
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=postgres
DB_SSLMODE=disable
```

### 3. Start the Development Environment

#### Option 1: Using Docker Compose (Recommended)

This will start both the API and PostgreSQL database:

```bash
docker-compose up -d
```

The API will be available at http://localhost:8080

To view logs:

```bash
docker-compose logs -f api
```

To stop the services:

```bash
docker-compose down
```

#### Option 2: Running Locally

If you prefer to run the API directly on your machine:

1. Start a PostgreSQL instance:

```bash
docker-compose up -d postgres
```

2. Update your `.env` file to use `localhost` as the DB_HOST:

```
DB_HOST=localhost
```

3. Install dependencies:

```bash
go mod download
```

4. Run the API:

```bash
go run cmd/api/main.go
```

### 4. Verify the Setup

Once the API is running, you can verify it's working by accessing the health endpoint:

```bash
curl http://localhost:8080/health
```

You should see a response like:

```json
{
  "status": "ok",
  "version": "dev"
}
```

## Development Workflow

### Making Changes

1. Create a new branch for your feature or bug fix:

```bash
git checkout -b feature/your-feature-name
```

2. Make your changes to the codebase
3. Run tests to ensure everything works:

```bash
go test ./...
```

4. Commit your changes:

```bash
git add .
git commit -m "Add your meaningful commit message"
```

### Testing the API

You can use tools like [curl](https://curl.se/) or [Postman](https://www.postman.com/) to test the API endpoints.

#### Example: Creating an Item

```bash
curl -X POST http://localhost:8080/items \
  -H "Content-Type: application/json" \
  -d '{"name": "Test Item"}'
```

Expected response:

```json
{
  "id": 1,
  "name": "Test Item",
  "created_at": "2025-09-05T16:00:17Z"
}
```

## Troubleshooting

### API Won't Start

If the API fails to start, check:

1. The PostgreSQL database is running and accessible
2. Your environment variables are correctly set
3. The logs for any specific error messages:

```bash
docker-compose logs api
```

### Database Connection Issues

If you see database connection errors:

1. Verify PostgreSQL is running:

```bash
docker-compose ps
```

2. Check you can connect to the database:

```bash
docker-compose exec postgres psql -U postgres -c "SELECT 1"
```

3. Ensure the database connection details in your `.env` file match the PostgreSQL configuration

### Migrations Not Running

If database migrations aren't running:

1. Check the API logs for migration errors
2. Try running migrations manually:

```bash
docker-compose exec api sh -c "cd /app && go run cmd/migrate/main.go"
```

## Additional Resources

- [Go Documentation](https://golang.org/doc/)
- [PostgreSQL Documentation](https://www.postgresql.org/docs/)
- [Docker Documentation](https://docs.docker.com/)
- [Chi Router Documentation](https://github.com/go-chi/chi)
