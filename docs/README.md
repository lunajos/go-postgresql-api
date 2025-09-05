# Raging Racoons API Documentation

Welcome to the documentation for the Raging Racoons API. This documentation provides comprehensive guides for setting up, configuring, and developing with the API.

## Table of Contents

### Database
- [Database Setup Guide](database/setup.md) - Instructions for setting up the PostgreSQL database
- [Database User Management](database/users.md) - Managing database users and permissions
- [Database Migrations Guide](database/migrations.md) - Working with and managing database migrations

### Environment
- [Environment Variables Guide](environment/variables.md) - Reference for all environment variables used by the API

### Development
- [Local Development Guide](development/local_setup.md) - Step-by-step instructions for local development
- [Docker Database Guide](development/docker-db.md) - Managing PostgreSQL in Docker with temporary storage
- [Troubleshooting Guide](development/troubleshooting.md) - Solutions for common issues

### API
- [API Endpoints Documentation](api/endpoints.md) - Detailed information about API endpoints
- [Postman Collection](api/postman_collection.json) - Ready-to-import Postman collection for testing

## Quick Start

For the fastest way to get started:

1. Set up your database:
   ```bash
   ./scripts/setup_db.sh
   ```

2. Configure your environment:
   ```bash
   cp .env.example .env
   # Edit .env with your database credentials
   ```

3. Start the API:
   ```bash
   # Using Docker
   docker-compose up -d
   
   # Or directly
   go run cmd/api/main.go
   ```

4. Test the API:
   ```bash
   curl http://localhost:8080/health
   ```

## API Endpoints

### Health Check

```
GET /health
```

Response:
```json
{
  "status": "ok",
  "version": "<app version>"
}
```

### Create Item

```
POST /items
```

Request:
```json
{
  "name": "Example Item"
}
```

Response:
```json
{
  "id": 1,
  "name": "Example Item",
  "created_at": "2025-09-05T16:00:17Z"
}
```
