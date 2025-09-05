# Raging Racoons API

A production-grade Go API scaffold with PostgreSQL integration.

## Documentation

Comprehensive documentation is available in the [docs](docs/) directory:

- [Database Setup](docs/database/setup.md) - Instructions for setting up PostgreSQL
- [Database User Management](docs/database/users.md) - Managing database users and permissions
- [Database Migrations](docs/database/migrations.md) - Working with and managing migrations
- [Environment Variables](docs/environment/variables.md) - Configuration reference
- [Local Development Guide](docs/development/local_setup.md) - Development workflow
- [Troubleshooting Guide](docs/development/troubleshooting.md) - Solutions for common issues
- [API Documentation](docs/api/endpoints.md) - API endpoints reference
- [Postman Collection](docs/api/postman_collection.json) - Ready-to-import Postman collection

## Features

- Clean architecture with separation of concerns
- Configuration management via environment variables
- PostgreSQL database integration
- Database migrations
- Health check endpoint
- RESTful API endpoints
- Docker and docker-compose support for local development
- Graceful shutdown

## Project Structure

```
.
├── cmd
│   └── api                 # Application entrypoint
├── internal
│   ├── api                 # API handlers
│   ├── config              # Configuration management
│   ├── database            # Database connection and utilities
│   ├── middleware          # HTTP middleware
│   ├── models              # Data models and repositories
│   ├── server              # HTTP server setup
│   ├── services            # Business logic services
│   └── utils               # Utility functions
├── migrations              # Database migrations
├── scripts                 # Utility scripts
├── deployments             # Deployment configurations
├── Dockerfile              # Docker image definition
├── docker-compose.yml      # Local development environment
└── README.md               # This file
```

## Requirements

- Go 1.18+
- PostgreSQL 12+
- Docker and docker-compose (for local development)

## Getting Started

### Quick Start (with Docker)

1. Clone the repository
2. Copy `.env.example` to `.env` and adjust values if needed
3. Start the application with docker-compose:

```bash
docker-compose up -d
```

4. The API will be available at http://localhost:8080

#### Docker Database Reset

The PostgreSQL database in Docker uses temporary storage in `/tmp/postgres_data`. To reset the database to a clean state:

```bash
./scripts/reset-db.sh
```

This allows you to start from scratch whenever needed, keeping your Docker database separate from any system-installed PostgreSQL instances.

See the [Docker Database Guide](docs/development/docker-db.md) for more details.

### Manual Database Setup

If you prefer to set up the database manually, use the provided setup script:

```bash
# Make the script executable if needed
chmod +x scripts/setup_db.sh

# Run with default settings
./scripts/setup_db.sh

# Or customize the database settings
./scripts/setup_db.sh --host=localhost --port=5432 --user=postgres --password=postgres --db-name=api_db --app-user=api_user --app-password=secure_password
```

The script will create the database, user, and required tables, then output the environment variables you should use.

### Manual Setup

1. Clone the repository
2. Copy `.env.example` to `.env` and adjust values
3. Install dependencies:

```bash
go mod download
```

4. Start a PostgreSQL database
5. Run the application:

```bash
go run cmd/api/main.go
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
  "created_at": "2025-09-05T15:51:02Z"
}
```

## Development

### Database Migrations

#### Migration Options

The API supports two ways to handle database migrations:

1. **Automatic Migrations (Default)**: Migrations run automatically on startup
   ```
   # In your .env file
   RUN_MIGRATIONS=true  # This is the default
   ```

2. **Disable Migrations**: Skip migrations if you prefer to manage the database schema manually
   ```
   # In your .env file
   RUN_MIGRATIONS=false
   ```

#### Adding New Migrations

Create new migration files in the `migrations` directory following the naming convention:

```
<version>_<description>.[up|down].sql
```

Example:
```
000002_add_user_table.up.sql
000002_add_user_table.down.sql
```

See the [Database Migrations Guide](docs/database/migrations.md) for more details.

### Building for Production

```bash
docker build -t raging-racoons-api .
```

## License

MIT
